package platformsettings

import (
	"context"
	"strconv"
	"unicode/utf8"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
)

// validPage 限制分页取值与检索长度，避免无效请求进入下游。
func validPage(page, size int32, word string) bool {
	return page > 0 && size > 0 && size <= 100 && utf8.RuneCountInString(word) <= 128
}

// singleValue 必须指定一种标量类型，保留布尔假值与数值零的显式含义。
func singleValue(text *string, number *int32, flag *bool) bool {
	return text != nil && number == nil && flag == nil || text == nil && number != nil && flag == nil || text == nil && number == nil && flag != nil
}

// validParameter 验证返回的有类型值，并拒绝与声明类型不一致的响应。
func validParameter(v *platform.SettingParameter) bool {
	if v == nil || !singleValue(v.StringValue, v.NumberValue, v.BooleanValue) {
		return false
	}
	return v.ValueType == "number" && v.NumberValue != nil || v.ValueType == "string" && v.StringValue != nil || v.ValueType == "boolean" && v.BooleanValue != nil
}

// saved 严格检查写入主键和审计字段名，不记录值或下游原文。
func saved(ctx context.Context, path string, v *platform.SettingSaved, err error) (types.SettingSaved, error) {
	var out types.SettingSaved
	if err != nil {
		return out, err
	}
	if v == nil || path == "" && v.Id <= 0 || path != "" && strconv.FormatInt(v.Id, 10) != path {
		return out, status.ErrUnavailable
	}
	for _, field := range v.ChangedFields {
		switch field {
		case "code", "name", "description", "sort_order", "enabled", "type_id", "value", "label", "color", "icon", "group_id", "config_key", "value_type", "config_value":
		default:
			return out, status.ErrUnavailable
		}
	}
	middleware.MarkAdminChange(ctx, &identity.AdminChange{ChangedFields: v.ChangedFields})
	out.Id = strconv.FormatInt(v.Id, 10)
	return out, nil
}

// viewSettingDictType 将字典类型主键转为十进制字符串。
func viewSettingDictType(v *platform.SettingDictType) types.SettingDictType {
	return types.SettingDictType{Id: strconv.FormatInt(v.Id, 10), Code: v.Code, Name: v.Name, Description: v.Description, SortOrder: v.SortOrder, Enabled: v.Enabled}
}

// viewSettingConfigGroup 将参数分组主键转为十进制字符串。
func viewSettingConfigGroup(v *platform.SettingConfigGroup) types.SettingConfigGroup {
	return types.SettingConfigGroup{Id: strconv.FormatInt(v.Id, 10), Code: v.Code, Name: v.Name, Description: v.Description, SortOrder: v.SortOrder, Enabled: v.Enabled}
}

// viewSettingDictItem 返回历史标签及所属类型的启用状态。
func viewSettingDictItem(v *platform.SettingDictItem) types.SettingDictItem {
	return types.SettingDictItem{Id: strconv.FormatInt(v.Id, 10), TypeId: strconv.FormatInt(v.TypeId, 10), Value: v.Value, Label: v.Label, Color: v.Color, Icon: v.Icon, SortOrder: v.SortOrder, Enabled: v.Enabled, TypeEnabled: v.TypeEnabled}
}

// viewSettingParameter 维持参数原始类型，不以字符串替代数值或布尔字段。
func viewSettingParameter(v *platform.SettingParameter) types.SettingParameter {
	return types.SettingParameter{Id: strconv.FormatInt(v.Id, 10), GroupId: strconv.FormatInt(v.GroupId, 10), ConfigKey: v.ConfigKey, Name: v.Name, Description: v.Description, Enabled: v.Enabled, ValueType: v.ValueType, NumberValue: v.NumberValue, BooleanValue: v.BooleanValue, StringValue: v.StringValue, GroupEnabled: v.GroupEnabled}
}
