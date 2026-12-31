package model

import (
	"context"
	"database/sql"
	"slices"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
)

// insertMode 创建模式及独立媒体引用，空串按未配置处理。
func (d Drafts) insertMode(ctx context.Context, cat int64, code, name, en, icon, background string, order int32) (int64, error) {
	id := idgen.Rhythm()
	_, err := d.Tx.ExecContext(ctx, `INSERT INTO rhythm.mode(id,category_id,code,name,name_en,icon,background,sort_order)
 VALUES($1,$2,$3,$4,nullif($5,''),nullif($6,''),nullif($7,''),$8)`, id, cat, code, name, en, icon, background, order)
	return id, err
}

// SaveRhythmMode 提交完整模式属性，已有模式必须属于当前草稿的指定分类。
func (d Drafts) SaveRhythmMode(ctx context.Context, in *pb.RhythmModeInput) (*pb.RhythmDraftResult, error) {
	if !draftText(in.Code, 64, true) || !draftName(in.Name, in.NameEn) {
		return nil, draftBad
	}
	if err := d.lockDraft(ctx, in.Id); err != nil {
		return nil, err
	}
	if err := d.lockRevision(ctx, *in.Id, in.CategoryId, true); err != nil {
		return nil, err
	}
	if err := d.validateRefs(ctx, nil, nil, in.Icon, in.Background); err != nil {
		return nil, err
	}
	if in.ModeId == nil {
		id, err := d.insertMode(ctx, *in.CategoryId, in.Code, in.Name, in.NameEn, in.Icon, in.Background, in.SortOrder)
		return draftSaved(*in.Id, id, "mode"), err
	}
	var old pb.RhythmModeView
	err := d.Tx.QueryRowContext(ctx, `SELECT code,name,coalesce(name_en,''),coalesce(icon,''),coalesce(background,''),sort_order
 FROM rhythm.mode WHERE id=$1 AND category_id=$2`, *in.ModeId, *in.CategoryId).Scan(&old.Code, &old.Name, &old.NameEn, &old.Icon, &old.Background, &old.SortOrder)
	if err != nil {
		return nil, err
	}
	out := draftSaved(*in.Id, *in.ModeId)
	if old.Code != in.Code || old.Name != in.Name || old.NameEn != in.NameEn || old.Icon != in.Icon || old.Background != in.Background || old.SortOrder != in.SortOrder {
		_, err = d.Tx.ExecContext(ctx, `UPDATE rhythm.mode SET code=$2,name=$3,name_en=nullif($4,''),icon=nullif($5,''),background=nullif($6,''),sort_order=$7,updated_at=statement_timestamp() WHERE id=$1`, *in.ModeId, in.Code, in.Name, in.NameEn, in.Icon, in.Background, in.SortOrder)
		out.ChangedFields = []string{"mode"}
	}
	return out, err
}

// RemoveRhythmMode 在同一事务先移除子级，再移除模式，其他版本不受影响。
func (d Drafts) RemoveRhythmMode(ctx context.Context, in *pb.RhythmModeTarget) (*pb.RhythmDraftResult, error) {
	if _, err := d.draftCategory(ctx, in.Id, in.ModeId, nil); err != nil {
		return nil, err
	}
	for _, query := range []string{
		"DELETE FROM rhythm.segment WHERE level_id IN (SELECT id FROM rhythm.level WHERE mode_id=$1)",
		"DELETE FROM rhythm.level WHERE mode_id=$1",
		"DELETE FROM rhythm.mode_model WHERE mode_id=$1",
		"DELETE FROM rhythm.mode_capability WHERE mode_id=$1",
		"DELETE FROM rhythm.mode WHERE id=$1",
	} {
		if _, err := d.Tx.ExecContext(ctx, query, *in.ModeId); err != nil {
			return nil, err
		}
	}
	return draftSaved(*in.Id, *in.ModeId, "mode"), nil
}

// insertFit 用同一个分类和模式主键重建两类限制，按批量参数传入各关联的独立雪花主键。
func (d Drafts) insertFit(ctx context.Context, cat, mode int64, models []int64, caps []string) error {
	if len(models) > 0 {
		ids := make([]int64, len(models))
		for i := range ids {
			ids[i] = idgen.Rhythm()
		}
		if _, err := d.Tx.ExecContext(ctx, `INSERT INTO rhythm.mode_model(id,category_id,mode_id,model_id)
 SELECT x.id,$1,$2,x.model FROM unnest($3::bigint[],$4::bigint[]) x(id,model)`, cat, mode, ids, models); err != nil {
			return err
		}
	}
	if len(caps) > 0 {
		ids := make([]int64, len(caps))
		for i := range ids {
			ids[i] = idgen.Rhythm()
		}
		if _, err := d.Tx.ExecContext(ctx, `INSERT INTO rhythm.mode_capability(id,category_id,mode_id,capability_code)
 SELECT x.id,$1,$2,x.code FROM unnest($3::bigint[],$4::text[]) x(id,code)`, cat, mode, ids, caps); err != nil {
			return err
		}
	}
	return nil
}

// validFit 限制清单大小并拒绝非法编码及重复项，保留历史零主键和负主键。
func validFit(models []int64, caps []string) bool {
	if len(models) > 200 || len(caps) > 200 {
		return false
	}
	for i, id := range models {
		if slices.Contains(models[:i], id) {
			return false
		}
	}
	for i, code := range caps {
		if !draftText(code, 64, true) || slices.Contains(caps[:i], code) {
			return false
		}
	}
	return true
}

// readFit 仅查询目标版本关联模式的适配限制。
func (d Drafts) readFit(ctx context.Context, id, mode *int64) (*pb.RhythmModeView, error) {
	if id == nil || mode == nil {
		return nil, draftBad
	}
	m := &pb.RhythmModeView{}
	if err := d.Tx.QueryRowContext(ctx, "SELECT m.id FROM rhythm.mode m JOIN rhythm.release_category r ON r.category_id=m.category_id WHERE r.release_id=$1 AND m.id=$2", *id, *mode).Scan(&m.Id); err != nil {
		return nil, err
	}
	// 分类的复合外键保证该模式内所有型号关系均与分类一致。
	err := draftRows(ctx, d.Tx, m.Id, "SELECT model_id FROM rhythm.mode_model WHERE mode_id=$1 ORDER BY model_id", func(row *sql.Rows) error {
		var v int64
		if err := row.Scan(&v); err != nil {
			return err
		}
		m.ModelIds = append(m.ModelIds, v)
		return nil
	})
	if err != nil {
		return nil, err
	}
	// 采用固定字节顺序，便于与提交的集合对比。
	err = draftRows(ctx, d.Tx, m.Id, `SELECT capability_code FROM rhythm.mode_capability WHERE mode_id=$1 ORDER BY capability_code COLLATE "C"`, func(row *sql.Rows) error {
		var code string
		if err := row.Scan(&code); err != nil {
			return err
		}
		m.Capabilities = append(m.Capabilities, code)
		return nil
	})
	return m, err
}

// SetRhythmFit 替换前通过设备服务复查启用状态，失败保留原适配关系。
func (d Drafts) SetRhythmFit(ctx context.Context, in *pb.RhythmFitInput) (*pb.RhythmDraftResult, error) {
	if !validFit(in.ModelIds, in.Capabilities) {
		return nil, draftBad
	}
	cat, err := d.draftCategory(ctx, in.Id, in.ModeId, nil)
	if err != nil {
		return nil, err
	}
	if err = d.validateRefs(ctx, in.ModelIds, in.Capabilities); err != nil {
		return nil, err
	}
	before, err := d.readFit(ctx, in.Id, in.ModeId)
	if err != nil {
		return nil, err
	}
	models, caps := slices.Clone(in.ModelIds), slices.Clone(in.Capabilities)
	slices.Sort(models)
	slices.Sort(caps)
	out := draftSaved(*in.Id, *in.ModeId)
	if !slices.Equal(before.ModelIds, models) {
		if _, err = d.Tx.ExecContext(ctx, "DELETE FROM rhythm.mode_model WHERE mode_id=$1", *in.ModeId); err != nil {
			return nil, err
		}
		out.ChangedFields = append(out.ChangedFields, "model_ids")
	} else {
		models = nil
	}
	if !slices.Equal(before.Capabilities, caps) {
		if _, err = d.Tx.ExecContext(ctx, "DELETE FROM rhythm.mode_capability WHERE mode_id=$1", *in.ModeId); err != nil {
			return nil, err
		}
		out.ChangedFields = append(out.ChangedFields, "capabilities")
	} else {
		caps = nil
	}
	return out, d.insertFit(ctx, cat, *in.ModeId, models, caps)
}

// PreviewRhythmFit 只使用模拟能力，不调用真实设备或产生设备指令。
func (d Drafts) PreviewRhythmFit(ctx context.Context, in *pb.RhythmFitPreview) (*pb.RhythmFitResult, error) {
	if !validFit(nil, in.Capabilities) {
		return nil, draftBad
	}
	m, err := d.readFit(ctx, in.Id, in.ModeId)
	if err != nil {
		return nil, err
	}
	return fitResult(m, in.ModelId, in.Capabilities), nil
}
