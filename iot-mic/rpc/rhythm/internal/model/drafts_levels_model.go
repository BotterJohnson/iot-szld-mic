package model

import (
	"context"
	"database/sql"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
)

// insertLevel 保留调用方声明的原始静态频率，不由动态分段推导。
func (d Drafts) insertLevel(ctx context.Context, cat, mode int64, code, name, en string, rate, order int32) (int64, error) {
	id := idgen.Rhythm()
	_, err := d.Tx.ExecContext(ctx, `INSERT INTO rhythm.level(id,category_id,mode_id,code,name,name_en,static_rate,sort_order)
 VALUES($1,$2,$3,$4,$5,nullif($6,''),$7,$8)`, id, cat, mode, code, name, en, rate, order)
	return id, err
}

// insertSegments 保留每段原始位置，一条语句写入完整清单。
func (d Drafts) insertSegments(ctx context.Context, cat, level int64, segs []*pb.RhythmSegment) error {
	if len(segs) == 0 {
		return nil
	}
	ids := make([]int64, len(segs))
	positions, rates, durations := make([]int32, len(segs)), make([]int32, len(segs)), make([]int32, len(segs))
	for i, s := range segs {
		ids[i] = idgen.Rhythm()
		positions[i] = s.Position
		rates[i] = s.RateTenths
		durations[i] = s.DurationMinutes
	}
	_, err := d.Tx.ExecContext(ctx, `INSERT INTO rhythm.segment(id,category_id,level_id,position,rate_tenths,duration_minutes)
 SELECT x.id,$1,$2,x.pos,x.rate,x.minutes FROM unnest($3::bigint[],$4::integer[],$5::integer[],$6::integer[]) x(id,pos,rate,minutes)`, cat, level, ids, positions, rates, durations)
	return err
}

// sameSegments 比较有序分段，未改变时保留已有分段主键。
func (d Drafts) sameSegments(ctx context.Context, level int64, segs []*pb.RhythmSegment) (bool, error) {
	i := 0
	equal := true
	// 按原始位置逐个比较，不以总时长相同代替内容相同。
	err := draftRows(ctx, d.Tx, level, "SELECT position,rate_tenths,duration_minutes FROM rhythm.segment WHERE level_id=$1 ORDER BY position", func(row *sql.Rows) error {
		var pos, rate, minutes int32
		if err := row.Scan(&pos, &rate, &minutes); err != nil {
			return err
		}
		if i >= len(segs) || pos != segs[i].Position || rate != segs[i].RateTenths || minutes != segs[i].DurationMinutes {
			equal = false
		}
		i++
		return nil
	})
	return equal && i == len(segs), err
}

// SaveRhythmLevel 校验完整清单后再编辑档位及分段，任一子项失败时事务回滚。
func (d Drafts) SaveRhythmLevel(ctx context.Context, in *pb.RhythmLevelInput) (*pb.RhythmDraftResult, error) {
	if !draftName(in.Name, in.NameEn) || !draftText(in.Code, 64, true) || !CheckRhythmLevel(in.StaticRate, in.Segments).Valid {
		return nil, draftBad
	}
	cat, err := d.draftCategory(ctx, in.Id, in.ModeId, nil)
	if err != nil {
		return nil, err
	}
	if in.LevelId == nil {
		id, err := d.insertLevel(ctx, cat, *in.ModeId, in.Code, in.Name, in.NameEn, in.StaticRate, in.SortOrder)
		if err != nil {
			return nil, err
		}
		return draftSaved(*in.Id, id, "level", "segments"), d.insertSegments(ctx, cat, id, in.Segments)
	}
	var old pb.RhythmLevelView
	err = d.Tx.QueryRowContext(ctx, "SELECT code,name,coalesce(name_en,''),static_rate,sort_order FROM rhythm.level WHERE id=$1 AND mode_id=$2", *in.LevelId, *in.ModeId).Scan(&old.Code, &old.Name, &old.NameEn, &old.StaticRate, &old.SortOrder)
	if err != nil {
		return nil, err
	}
	out := draftSaved(*in.Id, *in.LevelId)
	if old.Code != in.Code || old.Name != in.Name || old.NameEn != in.NameEn || old.StaticRate != in.StaticRate || old.SortOrder != in.SortOrder {
		if _, err = d.Tx.ExecContext(ctx, `UPDATE rhythm.level SET code=$2,name=$3,name_en=nullif($4,''),static_rate=$5,sort_order=$6,updated_at=statement_timestamp() WHERE id=$1`,
			*in.LevelId, in.Code, in.Name, in.NameEn, in.StaticRate, in.SortOrder); err != nil {
			return nil, err
		}
		out.ChangedFields = append(out.ChangedFields, "level")
	}
	same, err := d.sameSegments(ctx, *in.LevelId, in.Segments)
	if err != nil {
		return nil, err
	}
	if !same {
		if _, err = d.Tx.ExecContext(ctx, "DELETE FROM rhythm.segment WHERE level_id=$1", *in.LevelId); err != nil {
			return nil, err
		}
		if err = d.insertSegments(ctx, cat, *in.LevelId, in.Segments); err != nil {
			return nil, err
		}
		out.ChangedFields = append(out.ChangedFields, "segments")
	}
	return out, nil
}

// RemoveRhythmLevel 删除前校验目标版本的可修改性，不允许移走已冻结的档位。
func (d Drafts) RemoveRhythmLevel(ctx context.Context, in *pb.RhythmLevelTarget) (*pb.RhythmDraftResult, error) {
	if _, err := d.draftCategory(ctx, in.Id, nil, in.LevelId); err != nil {
		return nil, err
	}
	if _, err := d.Tx.ExecContext(ctx, "DELETE FROM rhythm.segment WHERE level_id=$1", *in.LevelId); err != nil {
		return nil, err
	}
	if _, err := d.Tx.ExecContext(ctx, "DELETE FROM rhythm.level WHERE id=$1", *in.LevelId); err != nil {
		return nil, err
	}
	return draftSaved(*in.Id, *in.LevelId, "level", "segments"), nil
}
