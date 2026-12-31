package model

import (
	"context"
	"database/sql"
	"errors"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
)

// LegacyKind 仅由三组独立 RPC 在服务内固定，不从请求读取表名或用途。
type LegacyKind uint8

const (
	LegacyMode LegacyKind = iota + 1
	LegacyGroup
	LegacyRx
)

// ErrLegacyGroup 不允许越过停用或缺失的上级分类建立新关联。
var ErrLegacyGroup = errors.New("处方分类不可用")

// LegacyEntry 独立模式、处方分类与处方共用的存储投影，不关联律动发布目录。
type LegacyEntry struct {
	ID                                         int64
	Code, Name, NameEn, Icon, Animation, Color string
	Enabled, GroupEnabled                      bool
	SortOrder, ProtocolValue, DurationMinutes  int32
	Rate                                       *int32
	GroupID                                    *int64
}

// LegacyFilter 只对处方开放分类主键过滤，保留零值和负数。
type LegacyFilter struct {
	Keyword        string
	Enabled        *bool
	Page, PageSize int32
	GroupID        *int64
}

// legacySource 受信枚举对应固定表和列，模式值、频率、分钟数均保留旧协议原值。
func legacySource(kind LegacyKind) (string, string, error) {
	switch kind {
	case LegacyMode:
		return "rhythm.device_mode", "p.protocol_value,p.duration_minutes,NULL::bigint,true", nil
	case LegacyGroup:
		return "rhythm.prescription_group", "0,0,NULL::bigint,true", nil
	case LegacyRx:
		return "rhythm.prescription", "p.protocol_value,p.duration_minutes,p.group_id,g.enabled", nil
	default:
		return "", "", errors.New("未知律动目录")
	}
}

// legacyColumns 查询和编辑均使用原始英文名，展示回退只在输出时处理。
const legacyColumns = `p.id,p.code,p.name,coalesce(p.name_en,''),coalesce(p.icon,''),coalesce(p.animation,''),
 coalesce(p.color,''),p.enabled,p.sort_order,p.rate,`

// legacyScan 保留分类频率未配置与数值零之间的差异。
func legacyScan(row interface{ Scan(...any) error }, v *LegacyEntry) error {
	return row.Scan(&v.ID, &v.Code, &v.Name, &v.NameEn, &v.Icon, &v.Animation, &v.Color, &v.Enabled, &v.SortOrder,
		&v.Rate, &v.ProtocolValue, &v.DurationMinutes, &v.GroupID, &v.GroupEnabled)
}

// legacyFrom 处方与所属分类按联合查询回显，分类停用后仍可在管理端看到原处方。
func legacyFrom(table string, kind LegacyKind) string {
	from := " FROM " + table + " p"
	if kind == LegacyRx {
		from += " JOIN rhythm.prescription_group g ON g.id=p.group_id"
	}
	return from
}

// LegacyList 同一只读快照内先统计再分页，以分类顺序、同级顺序和主键稳定排序。
func LegacyList(ctx context.Context, tx *sql.Tx, kind LegacyKind, f LegacyFilter) ([]LegacyEntry, int64, error) {
	table, cols, err := legacySource(kind)
	if err != nil {
		return nil, 0, err
	}
	source := legacyFrom(table, kind) + ` WHERE ($1::boolean IS NULL OR p.enabled=$1) AND
 (strpos(lower(p.code),lower($2))>0 OR strpos(lower(p.name),lower($2))>0 OR strpos(lower(p.name_en),lower($2))>0)`
	order := "p.sort_order,p.id"
	args := []any{f.Enabled, f.Keyword}
	if kind == LegacyRx {
		order = "g.sort_order,g.id," + order
		source += " AND ($3::bigint IS NULL OR p.group_id=$3)"
		args = append(args, f.GroupID)
	}
	var count int64
	if err := tx.QueryRowContext(ctx, "SELECT count(*)"+source, args...).Scan(&count); err != nil {
		return nil, 0, err
	}
	offset := int64(f.Page-1) * int64(f.PageSize)
	if offset >= count {
		return nil, count, nil
	}
	limit := " LIMIT $3 OFFSET $4"
	if kind == LegacyRx {
		limit = " LIMIT $4 OFFSET $5"
	}
	rows, err := tx.QueryContext(ctx, "SELECT "+legacyColumns+cols+source+" ORDER BY "+order+limit, append(args, f.PageSize, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []LegacyEntry
	for rows.Next() {
		var v LegacyEntry
		if err := legacyScan(rows, &v); err != nil {
			return nil, 0, err
		}
		out = append(out, v)
	}
	return out, count, rows.Err()
}

// legacyDifferent 判断可选数值是否变化，空值不能转作零值。
func legacyDifferent[T comparable](a, b *T) bool {
	return (a == nil) != (b == nil) || a != nil && b != nil && *a != *b
}

// legacyChanges 审计只返回实际涉及的字段名，绝不返回素材或参数原文。
func legacyChanges(kind LegacyKind, create bool, old, next LegacyEntry) []string {
	var fields []string
	// 按固定顺序记录字段，新增时未设置的可选值不进入摘要。
	mark := func(field string, changed bool) {
		if changed {
			fields = append(fields, field)
		}
	}
	mark("code", create)
	mark("name", create || old.Name != next.Name)
	mark("name_en", old.NameEn != next.NameEn)
	mark("icon", old.Icon != next.Icon)
	mark("animation", old.Animation != next.Animation)
	mark("color", old.Color != next.Color)
	mark("enabled", create || old.Enabled != next.Enabled)
	mark("sort_order", create || old.SortOrder != next.SortOrder)
	mark("rate", legacyDifferent(old.Rate, next.Rate))
	if kind != LegacyGroup {
		mark("protocol_value", create || old.ProtocolValue != next.ProtocolValue)
		mark("duration_minutes", create || old.DurationMinutes != next.DurationMinutes)
	}
	if kind == LegacyRx {
		mark("group_id", legacyDifferent(old.GroupID, next.GroupID))
	}
	return fields
}

// LegacySave 在事务中锁定目标，变更分类或重新启用处方时同时锁定启用中的上级。
func LegacySave(ctx context.Context, tx *sql.Tx, kind LegacyKind, id *int64, v LegacyEntry) (int64, []string, error) {
	table, cols, err := legacySource(kind)
	if err != nil {
		return 0, nil, err
	}
	var old LegacyEntry
	if id != nil {
		query := "SELECT " + legacyColumns + cols + legacyFrom(table, kind) + " WHERE p.id=$1 FOR UPDATE OF p"
		if err := legacyScan(tx.QueryRowContext(ctx, query, *id), &old); err != nil {
			return 0, nil, err
		}
		v.ID = *id
	} else {
		v.ID = idgen.Rhythm()
	}
	if kind == LegacyRx && (id == nil || legacyDifferent(old.GroupID, v.GroupID) || v.Enabled && !old.Enabled) {
		var enabled bool
		err := tx.QueryRowContext(ctx, "SELECT enabled FROM rhythm.prescription_group WHERE id=$1 FOR SHARE", v.GroupID).Scan(&enabled)
		if errors.Is(err, sql.ErrNoRows) || err == nil && !enabled {
			return 0, nil, ErrLegacyGroup
		}
		if err != nil {
			return 0, nil, err
		}
	}
	changed := legacyChanges(kind, id == nil, old, v)
	if len(changed) == 0 {
		return v.ID, nil, nil
	}
	// 共享值始终占相同参数位。稳定编码仅用于创建，不允许通过编辑覆盖。
	args := []any{v.ID, v.Name, v.NameEn, v.Icon, v.Animation, v.Color, v.Enabled, v.SortOrder, v.Rate}
	var query string
	if id == nil {
		columns := "id,name,name_en,icon,animation,color,enabled,sort_order,rate,code"
		values := "$1,$2,nullif($3,''),nullif($4,''),nullif($5,''),nullif($6,''),$7,$8,$9,$10"
		args = append(args, v.Code)
		if kind != LegacyGroup {
			columns += ",protocol_value,duration_minutes"
			values += ",$11,$12"
			args = append(args, v.ProtocolValue, v.DurationMinutes)
		}
		if kind == LegacyRx {
			columns += ",group_id"
			values += ",$13"
			args = append(args, v.GroupID)
		}
		query = "INSERT INTO " + table + "(" + columns + ") VALUES (" + values + ")"
	} else {
		query = "UPDATE " + table + ` SET name=$2,name_en=nullif($3,''),icon=nullif($4,''),animation=nullif($5,''),
     color=nullif($6,''),enabled=$7,sort_order=$8,rate=$9,updated_at=statement_timestamp()`
		if kind != LegacyGroup {
			query += ",protocol_value=$10,duration_minutes=$11"
			args = append(args, v.ProtocolValue, v.DurationMinutes)
		}
		if kind == LegacyRx {
			query += ",group_id=$12"
			args = append(args, v.GroupID)
		}
		query += " WHERE id=$1"
	}
	if _, err := tx.ExecContext(ctx, query, args...); err != nil {
		return 0, nil, err
	}
	return v.ID, changed, nil
}
