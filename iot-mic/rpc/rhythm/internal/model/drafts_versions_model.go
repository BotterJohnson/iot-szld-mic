package model

import (
	"context"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	draftBad      = status.Error(codes.InvalidArgument, "律动编辑参数错误")
	draftConflict = status.Error(codes.FailedPrecondition, "请编辑草稿中的未冻结修订")
	draftVersion  = regexp.MustCompile(`^[0-9]+([.][0-9]+){1,3}$`)
)

// draftText 校验数据库字段与控制字符，不对编码或版本号做数字转换。
func draftText(s string, max int, required bool) bool {
	return (!required || s != "") && s == strings.TrimSpace(s) && utf8.ValidString(s) && utf8.RuneCountInString(s) <= max && strings.IndexFunc(s, unicode.IsControl) < 0
}

// draftName 同步校验分类、模式和档位名称。
func draftName(name, en string) bool { return draftText(name, 128, true) && draftText(en, 160, false) }

// validateRefs 空引用不需访问其他服务，有引用时不可绕过认证过的服务。
func (d Drafts) validateRefs(ctx context.Context, models []int64, caps []string, files ...string) error {
	present := len(models) > 0 || len(caps) > 0
	for _, file := range files {
		if file != "" {
			present = true
		}
	}
	if !present {
		return nil
	}
	if d.Validate == nil {
		return status.Error(codes.Unavailable, "引用服务不可用")
	}
	return d.Validate(ctx, models, caps, files)
}

// draftSaved 仅返回稳定编号和已变更的字段名，审计不记录原文。
func draftSaved(version, id int64, fields ...string) *pb.RhythmDraftResult {
	return &pb.RhythmDraftResult{VersionId: version, Id: id, ChangedFields: fields}
}

// lockDraft 先锁版本再核对所属修订，避免发布、复制与编辑并发越过冻结保护。
func (d Drafts) lockDraft(ctx context.Context, id *int64) error {
	if id == nil {
		return draftBad
	}
	var state string
	if err := d.Tx.QueryRowContext(ctx, "SELECT status FROM rhythm.release_version WHERE id=$1 FOR UPDATE", *id).Scan(&state); err != nil {
		return err
	}
	if state != "draft" {
		return draftConflict
	}
	return nil
}

// ListRhythmVersions 在同一只读快照中分页，空页保留实际总数。
func (d Drafts) ListRhythmVersions(ctx context.Context, in *pb.RhythmVersionQuery) (*pb.RhythmVersionList, error) {
	if in.Page < 1 || in.PageSize < 1 || in.PageSize > 100 || !draftText(in.Keyword, 128, false) {
		return nil, draftBad
	}
	switch in.Status {
	case "", "draft", "published", "disabled":
	default:
		return nil, draftBad
	}
	const source = ` FROM rhythm.release_version WHERE ($1='' OR status=$1)
 AND (strpos(lower(name),lower($2))>0 OR strpos(version,$2)>0)`
	out := &pb.RhythmVersionList{}
	if err := d.Tx.QueryRowContext(ctx, "SELECT count(*)"+source, in.Status, in.Keyword).Scan(&out.Total); err != nil {
		return nil, err
	}
	rows, err := d.Tx.QueryContext(ctx, `SELECT id,version,name,status,is_default,floor(extract(epoch from published_at))::bigint`+source+`
 ORDER BY updated_at DESC,id DESC LIMIT $3 OFFSET $4`, in.Status, in.Keyword, in.PageSize, int64(in.Page-1)*int64(in.PageSize))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		v := &pb.RhythmVersionSummary{}
		if err := rows.Scan(&v.Id, &v.Version, &v.Name, &v.Status, &v.IsDefault, &v.PublishedAt); err != nil {
			return nil, err
		}
		out.Items = append(out.Items, v)
	}
	return out, rows.Err()
}

// GetRhythmVersion 读取含可编辑内容的版本详情，包括历史零主键。
func (d Drafts) GetRhythmVersion(ctx context.Context, in *pb.RhythmVersionTarget) (*pb.RhythmVersionDetail, error) {
	if in.Id == nil {
		return nil, draftBad
	}
	return LoadRhythmDetail(ctx, d.Tx, *in.Id)
}

// CreateRhythmDraft 复制时复用已冻结修订，可编辑修订始终另分配整棵树的编号。
func (d Drafts) CreateRhythmDraft(ctx context.Context, in *pb.RhythmDraftCreate) (*pb.RhythmDraftResult, error) {
	if len(in.Version) > 64 || !draftVersion.MatchString(in.Version) || !draftText(in.Name, 128, true) {
		return nil, draftBad
	}
	var source *pb.RhythmVersionDetail
	if in.SourceId != nil {
		var locked int64
		if err := d.Tx.QueryRowContext(ctx, "SELECT id FROM rhythm.release_version WHERE id=$1 FOR SHARE", *in.SourceId).Scan(&locked); err != nil {
			return nil, err
		}
		v, err := LoadRhythmDetail(ctx, d.Tx, locked)
		if err != nil {
			return nil, err
		}
		source = v
	}
	id := idgen.Rhythm()
	if _, err := d.Tx.ExecContext(ctx, `INSERT INTO rhythm.release_version(id,version,name) VALUES($1,$2,$3)`, id, in.Version, in.Name); err != nil {
		return nil, err
	}
	for _, c := range source.GetCategories() {
		cat := c.Id
		if !c.Frozen {
			var err error
			cat, err = d.cloneCategory(ctx, c)
			if err != nil {
				return nil, err
			}
		}
		if err := d.addCategory(ctx, id, cat, c.Code, c.SortOrder); err != nil {
			return nil, err
		}
	}
	fields := []string{"version", "name"}
	if len(source.GetCategories()) != 0 {
		fields = append(fields, "categories")
	}
	return draftSaved(id, id, fields...), nil
}

// UpdateRhythmDraft 草稿才允许修改版本号和名称，重复提交不刷新更新时间。
func (d Drafts) UpdateRhythmDraft(ctx context.Context, in *pb.RhythmDraftUpdate) (*pb.RhythmDraftResult, error) {
	if len(in.Version) > 64 || !draftVersion.MatchString(in.Version) || !draftText(in.Name, 128, true) {
		return nil, draftBad
	}
	if err := d.lockDraft(ctx, in.Id); err != nil {
		return nil, err
	}
	var version, name string
	if err := d.Tx.QueryRowContext(ctx, "SELECT version,name FROM rhythm.release_version WHERE id=$1", *in.Id).Scan(&version, &name); err != nil {
		return nil, err
	}
	out := draftSaved(*in.Id, *in.Id)
	if version != in.Version {
		out.ChangedFields = append(out.ChangedFields, "version")
	}
	if name != in.Name {
		out.ChangedFields = append(out.ChangedFields, "name")
	}
	if len(out.ChangedFields) > 0 {
		if _, err := d.Tx.ExecContext(ctx, "UPDATE rhythm.release_version SET version=$2,name=$3 WHERE id=$1", *in.Id, in.Version, in.Name); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// lockRevision 确认分类属于路径版本。即使历史数据存在可编辑修订共享，也先复制再允许写入。
func (d Drafts) lockRevision(ctx context.Context, id int64, category *int64, edit bool) error {
	if category == nil {
		return draftBad
	}
	var frozen, shared bool
	err := d.Tx.QueryRowContext(ctx, `SELECT c.frozen,EXISTS(SELECT FROM rhythm.release_category other WHERE other.category_id=c.id AND other.release_id<>$1)
 FROM rhythm.category c JOIN rhythm.release_category r ON r.category_id=c.id WHERE r.release_id=$1 AND c.id=$2 FOR UPDATE OF c`, id, *category).Scan(&frozen, &shared)
	if err != nil {
		return err
	}
	if edit && (frozen || shared) {
		return draftConflict
	}
	return nil
}

// draftCategory 确认草稿中的当前模式或档位归属，不能仅凭子项主键越过版本边界。
func (d Drafts) draftCategory(ctx context.Context, version, mode, level *int64) (int64, error) {
	if mode == nil && level == nil {
		return 0, draftBad
	}
	if err := d.lockDraft(ctx, version); err != nil {
		return 0, err
	}
	var category int64
	var err error
	if mode != nil {
		err = d.Tx.QueryRowContext(ctx, "SELECT category_id FROM rhythm.mode WHERE id=$1", *mode).Scan(&category)
	} else {
		err = d.Tx.QueryRowContext(ctx, "SELECT category_id FROM rhythm.level WHERE id=$1", *level).Scan(&category)
	}
	if err != nil {
		return 0, err
	}
	return category, d.lockRevision(ctx, *version, &category, true)
}
