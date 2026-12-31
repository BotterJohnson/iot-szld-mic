package model

import (
	"context"
	"database/sql"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
)

// insertCategory 为同编码修订分配递增号。复制可能同时涉及多个编码，统一按分类修订分配锁串行，避免交叉取锁。
func (d Drafts) insertCategory(ctx context.Context, code, name, en, icon string) (int64, error) {
	if _, err := d.Tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(6003,1)"); err != nil {
		return 0, err
	}
	id := idgen.Rhythm()
	_, err := d.Tx.ExecContext(ctx, `INSERT INTO rhythm.category(id,code,revision,name,name_en,icon)
 SELECT $1,$2::text,coalesce(max(revision),0)+1,$3,nullif($4,''),nullif($5,'') FROM rhythm.category WHERE code=$2::text`, id, code, name, en, icon)
	return id, err
}

// addCategory 版本目录关系始终使用独立主键，不复制旧关系编号。
func (d Drafts) addCategory(ctx context.Context, version, category int64, code string, order int32) error {
	_, err := d.Tx.ExecContext(ctx, `INSERT INTO rhythm.release_category(id,release_id,category_id,category_code,sort_order)
 VALUES($1,$2,$3,$4,$5)`, idgen.Rhythm(), version, category, code, order)
	return err
}

// cloneCategory 重新生成模式、适配、档位和分段主键，关系只指向新父节点。
func (d Drafts) cloneCategory(ctx context.Context, c *pb.RhythmCategoryView) (int64, error) {
	id, err := d.insertCategory(ctx, c.Code, c.Name, c.NameEn, c.Icon)
	if err != nil {
		return 0, err
	}
	for _, mode := range c.Modes {
		m, err := d.insertMode(ctx, id, mode.Code, mode.Name, mode.NameEn, mode.Icon, mode.Background, mode.SortOrder)
		if err != nil {
			return 0, err
		}
		if err = d.insertFit(ctx, id, m, mode.ModelIds, mode.Capabilities); err != nil {
			return 0, err
		}
		for _, level := range mode.Levels {
			l, err := d.insertLevel(ctx, id, m, level.Code, level.Name, level.NameEn, level.StaticRate, level.SortOrder)
			if err != nil {
				return 0, err
			}
			if err = d.insertSegments(ctx, id, l, level.Segments); err != nil {
				return 0, err
			}
		}
	}
	return id, nil
}

// CreateRhythmCategory 在当前草稿建立新分类及目录关系。
func (d Drafts) CreateRhythmCategory(ctx context.Context, in *pb.RhythmCategoryCreate) (*pb.RhythmDraftResult, error) {
	if !draftText(in.Code, 64, true) || !draftName(in.Name, in.NameEn) {
		return nil, draftBad
	}
	if err := d.lockDraft(ctx, in.Id); err != nil {
		return nil, err
	}
	if err := d.validateRefs(ctx, nil, nil, in.Icon); err != nil {
		return nil, err
	}
	id, err := d.insertCategory(ctx, in.Code, in.Name, in.NameEn, in.Icon)
	if err != nil {
		return nil, err
	}
	if err = d.addCategory(ctx, *in.Id, id, in.Code, in.SortOrder); err != nil {
		return nil, err
	}
	return draftSaved(*in.Id, id, "categories"), nil
}

// ReviseRhythmCategory 保持原目录顺序，仅替换当前版本对旧修订的引用。
func (d Drafts) ReviseRhythmCategory(ctx context.Context, in *pb.RhythmCategoryTarget) (*pb.RhythmDraftResult, error) {
	if err := d.lockDraft(ctx, in.Id); err != nil {
		return nil, err
	}
	if err := d.lockRevision(ctx, *in.Id, in.CategoryId, false); err != nil {
		return nil, err
	}
	version, err := LoadRhythmDetail(ctx, d.Tx, *in.Id)
	if err != nil {
		return nil, err
	}
	for _, c := range version.Categories {
		if c.Id != *in.CategoryId {
			continue
		}
		newID, err := d.cloneCategory(ctx, c)
		if err != nil {
			return nil, err
		}
		if _, err = d.Tx.ExecContext(ctx, "UPDATE rhythm.release_category SET category_id=$3 WHERE release_id=$1 AND category_id=$2", *in.Id, c.Id, newID); err != nil {
			return nil, err
		}
		return draftSaved(*in.Id, newID, "category_id"), nil
	}
	return nil, sql.ErrNoRows
}

// UpdateRhythmCategory 联系版本的排序可独立调整，只有显式提交内容时才要求未冻结。
func (d Drafts) UpdateRhythmCategory(ctx context.Context, in *pb.RhythmCategoryUpdate) (*pb.RhythmDraftResult, error) {
	content := in.Content
	if in.SortOrder == nil || content != nil && !draftName(content.Name, content.NameEn) {
		return nil, draftBad
	}
	if err := d.lockDraft(ctx, in.Id); err != nil {
		return nil, err
	}
	if err := d.lockRevision(ctx, *in.Id, in.CategoryId, content != nil); err != nil {
		return nil, err
	}
	out := draftSaved(*in.Id, *in.CategoryId)
	if content != nil {
		if err := d.validateRefs(ctx, nil, nil, content.Icon); err != nil {
			return nil, err
		}
		res, err := d.Tx.ExecContext(ctx, `UPDATE rhythm.category SET name=$2::text,name_en=nullif($3,''),icon=nullif($4,''),updated_at=statement_timestamp() WHERE id=$1
 AND (name,coalesce(name_en,''),coalesce(icon,'')) IS DISTINCT FROM ($2,$3,$4)`, *in.CategoryId, content.Name, content.NameEn, content.Icon)
		if err != nil {
			return nil, err
		}
		if n, _ := res.RowsAffected(); n > 0 {
			out.ChangedFields = append(out.ChangedFields, "category")
		}
	}
	res, err := d.Tx.ExecContext(ctx, `UPDATE rhythm.release_category SET sort_order=$3 WHERE release_id=$1 AND category_id=$2 AND sort_order<>$3`, *in.Id, *in.CategoryId, *in.SortOrder)
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n > 0 {
		out.ChangedFields = append(out.ChangedFields, "sort_order")
	}
	return out, nil
}

// RemoveRhythmCategory 只解除草稿中的关联，保留原修订和其他版本引用。
func (d Drafts) RemoveRhythmCategory(ctx context.Context, in *pb.RhythmCategoryTarget) (*pb.RhythmDraftResult, error) {
	if in.CategoryId == nil {
		return nil, draftBad
	}
	if err := d.lockDraft(ctx, in.Id); err != nil {
		return nil, err
	}
	var id int64
	err := d.Tx.QueryRowContext(ctx, `DELETE FROM rhythm.release_category WHERE release_id=$1 AND category_id=$2 RETURNING category_id`, *in.Id, *in.CategoryId).Scan(&id)
	return draftSaved(*in.Id, id, "categories"), err
}
