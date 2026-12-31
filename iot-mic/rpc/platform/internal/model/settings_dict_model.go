package model

import (
	"context"
	"strings"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

const (
	dictColumns = `i.id,i.type_id,i.value,i.label,coalesce(i.color,''),coalesce(i.icon,''),i.sort_order,i.enabled,t.enabled`
	dictSource  = ` FROM platform.sys_dict_item i JOIN platform.sys_dict_type t ON t.id=i.type_id`
)

// scanDictItem 保留所属类型与条目各自的启停状态。
func scanDictItem(row settingScanner) (*pb.SettingDictItem, error) {
	v := &pb.SettingDictItem{}
	err := row.Scan(&v.Id, &v.TypeId, &v.Value, &v.Label, &v.Color, &v.Icon, &v.SortOrder, &v.Enabled, &v.TypeEnabled)
	return v, err
}

// ListDictItems 管理端可按所属类型、启用状态或关键字查询维护对象。
func (s Settings) ListDictItems(ctx context.Context, in *pb.DictionaryItemPage) (*pb.SettingDictItemList, error) {
	if !settingPage(in.Page, in.PageSize, in.Keyword) {
		return nil, badSetting
	}
	source := dictSource + ` WHERE ($1::bigint IS NULL OR i.type_id=$1) AND ($2::boolean IS NULL OR i.enabled=$2)
 AND ($3::text='' OR strpos(lower(i.label),lower($3))>0 OR strpos(lower(i.value),lower($3))>0)`
	args := []any{in.TypeId, in.Enabled, strings.TrimSpace(in.Keyword)}
	items, total, err := readSettings(ctx, s.Tx, dictColumns, source, "t.sort_order,t.id,i.sort_order,i.id", args, in.Page, in.PageSize, scanDictItem)
	return &pb.SettingDictItemList{Total: total, Items: items}, err
}

// ListDictOptions 新记录只能使用已启用类型中可选的值，前端无法移除两层限制。
func (s Settings) ListDictOptions(ctx context.Context, in *pb.DictionaryOptionsQuery) (*pb.SettingDictItemList, error) {
	if !settingPage(in.Page, in.PageSize, "") || !settingCode.MatchString(in.Code) {
		return nil, badSetting
	}
	source := dictSource + " WHERE t.code=$1 AND t.enabled AND i.enabled"
	items, total, err := readSettings(ctx, s.Tx, dictColumns, source, "i.sort_order,i.id", []any{in.Code}, in.Page, in.PageSize, scanDictItem)
	return &pb.SettingDictItemList{Total: total, Items: items}, err
}

// ResolveDictHistory 精确匹配历史值，不丢失已停用类型或条目的展示样式。
func (s Settings) ResolveDictHistory(ctx context.Context, in *pb.DictionaryHistoryQuery) (*pb.SettingDictItem, error) {
	if !settingCode.MatchString(in.Code) || !validStableValue(in.Value) {
		return nil, badSetting
	}
	return scanDictItem(s.Tx.QueryRowContext(ctx, "SELECT "+dictColumns+dictSource+" WHERE t.code=$1 AND i.value=$2", in.Code, in.Value))
}

// validStableValue 拒绝前后空白，防止相同含义的稳定值因输入空白产生歧义。
func validStableValue(value string) bool {
	return settingText(value, 128, true) && value == strings.TrimSpace(value)
}

// validDictStyle 样式限定为颜色值和内置图标名称，不接受外链或自定义标记。
func validDictStyle(label, color, icon string, order *int32, enabled *bool) bool {
	return settingText(label, 128, true) && (color == "" || settingColor.MatchString(color)) && (icon == "" || settingIcon.MatchString(icon)) && order != nil && enabled != nil
}

// CreateDictItem 持有类型锁直到写入提交，由同类唯一约束解决并发重复。
func (s Settings) CreateDictItem(ctx context.Context, in *pb.NewDictItem) (*pb.SettingSaved, error) {
	if in.TypeId == nil || !validStableValue(in.Value) || !validDictStyle(in.Label, in.Color, in.Icon, in.SortOrder, in.Enabled) {
		return nil, badSetting
	}
	if err := s.requireParent(ctx, dictParent, *in.TypeId); err != nil {
		return nil, err
	}
	saved := &pb.SettingSaved{Id: idgen.Platform(), ChangedFields: []string{"type_id", "value", "label", "enabled", "sort_order"}}
	noteChange(saved, "color", in.Color != "")
	noteChange(saved, "icon", in.Icon != "")
	_, err := s.Tx.ExecContext(ctx, `INSERT INTO platform.sys_dict_item(id,type_id,value,label,color,icon,sort_order,enabled,created_by,updated_by)
 VALUES ($1,$2,$3,$4,nullif($5,''),nullif($6,''),$7,$8,$9,$9)`, saved.Id, *in.TypeId, in.Value, in.Label, in.Color, in.Icon, *in.SortOrder, *in.Enabled, in.ActorId)
	return saved, err
}

// UpdateDictItem 类型和稳定值不可变，重新启用条目时须再次核验类型。
func (s Settings) UpdateDictItem(ctx context.Context, in *pb.EditDictItem) (*pb.SettingSaved, error) {
	if in.Id == nil || !validDictStyle(in.Label, in.Color, in.Icon, in.SortOrder, in.Enabled) {
		return nil, badSetting
	}
	old, err := scanDictItem(s.Tx.QueryRowContext(ctx, "SELECT "+dictColumns+dictSource+" WHERE i.id=$1 FOR UPDATE OF i", *in.Id))
	if err != nil {
		return nil, err
	}
	if !old.Enabled && *in.Enabled {
		if err = s.requireParent(ctx, dictParent, old.TypeId); err != nil {
			return nil, err
		}
	}
	saved := &pb.SettingSaved{Id: old.Id}
	noteChange(saved, "label", old.Label != in.Label)
	noteChange(saved, "color", old.Color != in.Color)
	noteChange(saved, "icon", old.Icon != in.Icon)
	noteChange(saved, "sort_order", old.SortOrder != *in.SortOrder)
	noteChange(saved, "enabled", old.Enabled != *in.Enabled)
	if len(saved.ChangedFields) == 0 {
		return saved, nil
	}
	_, err = s.Tx.ExecContext(ctx, `UPDATE platform.sys_dict_item SET label=$2,color=nullif($3,''),icon=nullif($4,''),sort_order=$5,
 enabled=$6,updated_by=$7,updated_at=statement_timestamp() WHERE id=$1`, *in.Id, in.Label, in.Color, in.Icon, *in.SortOrder, *in.Enabled, in.ActorId)
	return saved, err
}
