package model

import (
	"context"
	"database/sql"
	"maps"
	"slices"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

// Drafts 将本次的事务与跨服务引用检查绑定，任何一步未通过时由上层回滚。
type Drafts struct {
	Tx       *sql.Tx
	Validate func(context.Context, []int64, []string, []string) error
}

// draftRows 每次完整读完一层，避免在同一事务的未关闭游标上发起子查询。
func draftRows(ctx context.Context, tx *sql.Tx, id int64, query string, read func(*sql.Rows) error) error {
	rows, err := tx.QueryContext(ctx, query, id)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		if err = read(rows); err != nil {
			return err
		}
	}
	return rows.Err()
}

// LoadRhythmDetail 在调用方的同一快照或版本锁内分层读取，不按分类或模式循环查库。
func LoadRhythmDetail(ctx context.Context, tx *sql.Tx, id int64) (*pb.RhythmVersionDetail, error) {
	v := &pb.RhythmVersionDetail{Id: id}
	if err := tx.QueryRowContext(ctx, `SELECT version,name,status,is_default,floor(extract(epoch from published_at))::bigint
 FROM rhythm.release_version WHERE id=$1`, id).Scan(&v.Version, &v.Name, &v.Status, &v.IsDefault, &v.PublishedAt); err != nil {
		return nil, err
	}
	cats := map[int64]*pb.RhythmCategoryView{}
	modes := map[int64]*pb.RhythmModeView{}
	levels := map[int64]*pb.RhythmLevelView{}
	// 分类顺序只属于目标版本，同一修订在其他版本可以位于不同位置。
	err := draftRows(ctx, tx, id, `SELECT c.id,c.code,c.revision,c.frozen,c.name,coalesce(c.name_en,''),coalesce(c.icon,''),r.sort_order
 FROM rhythm.release_category r JOIN rhythm.category c ON r.category_id=c.id WHERE r.release_id=$1 ORDER BY r.sort_order,c.id`, func(row *sql.Rows) error {
		c := &pb.RhythmCategoryView{}
		if err := row.Scan(&c.Id, &c.Code, &c.Revision, &c.Frozen, &c.Name, &c.NameEn, &c.Icon, &c.SortOrder); err != nil {
			return err
		}
		cats[c.Id] = c
		v.Categories = append(v.Categories, c)
		return nil
	})
	if err != nil || len(cats) == 0 {
		return v, err
	}
	// 模式按各自的分类主键归并，保留英文原值供草稿再次编辑。
	err = draftRows(ctx, tx, id, `SELECT m.category_id,m.id,m.code,m.name,coalesce(m.name_en,''),coalesce(m.icon,''),coalesce(m.background,''),m.sort_order
 FROM rhythm.release_category r JOIN rhythm.mode m ON r.category_id=m.category_id WHERE r.release_id=$1 ORDER BY m.sort_order,m.id`, func(row *sql.Rows) error {
		var parent int64
		m := &pb.RhythmModeView{}
		if err := row.Scan(&parent, &m.Id, &m.Code, &m.Name, &m.NameEn, &m.Icon, &m.Background, &m.SortOrder); err != nil {
			return err
		}
		c := cats[parent]
		if c == nil {
			return sql.ErrNoRows
		}
		modes[m.Id] = m
		c.Modes = append(c.Modes, m)
		return nil
	})
	if err != nil {
		return nil, err
	}
	// 型号与能力分别读取，防止两个多值集合相乘后产生重复限制。
	err = draftRows(ctx, tx, id, `SELECT x.mode_id,x.model_id FROM rhythm.release_category r JOIN rhythm.mode_model x
 ON r.category_id=x.category_id WHERE r.release_id=$1 ORDER BY x.model_id`, func(row *sql.Rows) error {
		var parent, modelID int64
		if err := row.Scan(&parent, &modelID); err != nil {
			return err
		}
		m := modes[parent]
		if m == nil {
			return sql.ErrNoRows
		}
		m.ModelIds = append(m.ModelIds, modelID)
		return nil
	})
	if err != nil {
		return nil, err
	}
	// 能力按稳定编码排序，避免预览和已发布目录出现不确定顺序。
	err = draftRows(ctx, tx, id, `SELECT x.mode_id,x.capability_code FROM rhythm.release_category r JOIN rhythm.mode_capability x
 ON r.category_id=x.category_id WHERE r.release_id=$1 ORDER BY x.capability_code`, func(row *sql.Rows) error {
		var parent int64
		var code string
		if err := row.Scan(&parent, &code); err != nil {
			return err
		}
		m := modes[parent]
		if m == nil {
			return sql.ErrNoRows
		}
		m.Capabilities = append(m.Capabilities, code)
		return nil
	})
	if err != nil {
		return nil, err
	}
	// 从 V2 视图取得协议数据区，缺段的草稿仍能回显，交由编辑器补齐。
	err = draftRows(ctx, tx, id, `SELECT l.mode_id,l.id,l.code,l.name,coalesce(l.name_en,''),l.static_rate,l.sort_order,
 coalesce(p.total_minutes,0),coalesce(p.prescription_no,0),coalesce(p.payload_hex,'')
 FROM rhythm.release_category r JOIN rhythm.level l ON r.category_id=l.category_id
 LEFT JOIN rhythm.level_payload p ON p.level_id=l.id WHERE r.release_id=$1 ORDER BY l.sort_order,l.id`, func(row *sql.Rows) error {
		var parent int64
		l := &pb.RhythmLevelView{}
		if err := row.Scan(&parent, &l.Id, &l.Code, &l.Name, &l.NameEn, &l.StaticRate, &l.SortOrder, &l.TotalMinutes, &l.PrescriptionNo, &l.PayloadHex); err != nil {
			return err
		}
		m := modes[parent]
		if m == nil {
			return sql.ErrNoRows
		}
		levels[l.Id] = l
		m.Levels = append(m.Levels, l)
		return nil
	})
	if err != nil {
		return nil, err
	}
	// 分段按位置排序，协议编号与档位主键始终使用不同字段。
	err = draftRows(ctx, tx, id, `SELECT s.level_id,s.position,s.rate_tenths,s.duration_minutes FROM rhythm.release_category r
 JOIN rhythm.segment s ON r.category_id=s.category_id WHERE r.release_id=$1 ORDER BY s.level_id,s.position`, func(row *sql.Rows) error {
		var parent int64
		p := &pb.RhythmSegment{}
		if err := row.Scan(&parent, &p.Position, &p.RateTenths, &p.DurationMinutes); err != nil {
			return err
		}
		l := levels[parent]
		if l == nil {
			return sql.ErrNoRows
		}
		l.Segments = append(l.Segments, p)
		return nil
	})
	if err != nil {
		return nil, err
	}
	if proto.Size(v) >= 4<<20 {
		return nil, status.Error(codes.FailedPrecondition, "律动目录超过传输上限")
	}
	return v, nil
}

// RhythmRefs 汇总所有分类与模式的外部引用，供发布和重新启用前批量复核。
func RhythmRefs(v *pb.RhythmVersionDetail) ([]int64, []string, []string) {
	models := map[int64]bool{}
	caps := map[string]bool{}
	files := map[string]bool{}
	for _, c := range v.GetCategories() {
		files[c.GetIcon()] = true
		for _, m := range c.GetModes() {
			files[m.GetIcon()] = true
			files[m.GetBackground()] = true
			for _, id := range m.GetModelIds() {
				models[id] = true
			}
			for _, code := range m.GetCapabilities() {
				caps[code] = true
			}
		}
	}
	delete(files, "")
	return slices.Sorted(maps.Keys(models)), slices.Sorted(maps.Keys(caps)), slices.Sorted(maps.Keys(files))
}

// RhythmFit 预览、目录和执行共用适配规则，未知型号不得匹配有型号限制的模式。
func RhythmFit(mode *pb.RhythmModeView, modelID *int64, capabilities []string) bool {
	return mode != nil && fitResult(mode, modelID, capabilities).Matched
}

// fitResult 同时列出未命中型号与缺失能力，避免每次只展示一个问题。
func fitResult(m *pb.RhythmModeView, id *int64, caps []string) *pb.RhythmFitResult {
	out := &pb.RhythmFitResult{ModelMatched: len(m.ModelIds) == 0 || id != nil && slices.Contains(m.ModelIds, *id)}
	for _, c := range m.Capabilities {
		if !slices.Contains(caps, c) {
			out.MissingCapabilities = append(out.MissingCapabilities, c)
		}
	}
	out.Matched = out.ModelMatched && len(out.MissingCapabilities) == 0
	return out
}

// CheckRhythmLevel 同时用于预检和保存，位置从一开始，不接受隐式重排或截断。
func CheckRhythmLevel(rate int32, segments []*pb.RhythmSegment) *pb.RhythmLevelCheck {
	out := &pb.RhythmLevelCheck{}
	// 只向客户端传递固定的字段标识和分类，不回显用户原文。
	issue := func(index int, field, reason string) {
		out.Issues = append(out.Issues, &pb.RhythmSegmentIssue{Index: int32(index), Field: field, Reason: reason})
	}
	if rate <= 0 {
		issue(0, "staticRate", "positive_required")
	}
	if len(segments) < 1 || len(segments) > 64 {
		issue(0, "segments", "count_1_to_64")
		return out
	}
	for i, s := range segments {
		if s.GetPosition() != int32(i+1) {
			issue(i+1, "position", "not_contiguous")
		}
		if s.GetRateTenths() < 10 || s.GetRateTenths() > 80 {
			issue(i+1, "rateTenths", "range_10_to_80")
		}
		if s.GetDurationMinutes() < 1 || s.GetDurationMinutes() > 255 {
			issue(i+1, "durationMinutes", "range_1_to_255")
		} else {
			out.TotalMinutes += s.DurationMinutes
		}
	}
	out.Valid = len(out.Issues) == 0
	if !out.Valid {
		out.TotalMinutes = 0
	}
	return out
}
