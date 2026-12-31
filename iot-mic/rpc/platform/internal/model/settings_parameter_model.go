package model

import (
	"context"
	"encoding/json"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/BotterJohnson/iot-szld-mic/internal/idgen"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	parameterColumns = `p.id,p.group_id,p.config_key,p.name,coalesce(p.description,''),p.enabled,g.enabled,p.value_type,p.config_value::text`
	parameterSource  = ` FROM platform.sys_config p JOIN platform.sys_config_group g ON g.id=p.group_id`
)

// parameterRules 按稳定键限定类型和范围；未注册的键不能借参数管理存取任意文本。
var parameterRules = map[string]string{
	"display.size":    "number",
	"display.compact": "boolean",
	"display.theme":   "string",
}

// parameterJSON 只在数据库边界编码已通过白名单和类型校验的单值。
func parameterJSON(key string, text *string, number *int32, flag *bool) (string, error) {
	switch parameterRules[key] {
	case "number":
		if number != nil && text == nil && flag == nil && *number >= 1 && *number <= 100 {
			return strconv.FormatInt(int64(*number), 10), nil
		}
	case "boolean":
		if flag != nil && text == nil && number == nil {
			return strconv.FormatBool(*flag), nil
		}
	case "string":
		if text != nil && number == nil && flag == nil && (*text == "light" || *text == "dark" || *text == "system") {
			raw, err := json.Marshal(*text)
			return string(raw), err
		}
	}
	return "", badSetting
}

// validParameterMeta 参数名称、说明和展示分组均不允许夹带敏感配置。
func validParameterMeta(name, description string, group *int64, enabled *bool) bool {
	return group != nil && enabled != nil && settingText(name, 100, true) && settingText(description, 500, false) && !settingSecret.MatchString(name) && !settingSecret.MatchString(description)
}

// scanParameter 存量参数也须通过当前规则，防止脏数据或机密原文通过管理端泄露。
func scanParameter(row settingScanner) (*pb.SettingParameter, error) {
	p := &pb.SettingParameter{}
	var raw string
	if err := row.Scan(&p.Id, &p.GroupId, &p.ConfigKey, &p.Name, &p.Description, &p.Enabled, &p.GroupEnabled, &p.ValueType, &raw); err != nil {
		return nil, err
	}
	invalid := status.Error(codes.FailedPrecondition, "存量参数不符合注册规则")
	if parameterRules[p.ConfigKey] != p.ValueType || !validParameterMeta(p.Name, p.Description, &p.GroupId, &p.Enabled) {
		return nil, invalid
	}
	var err error
	switch p.ValueType {
	case "number":
		err = json.Unmarshal([]byte(raw), &p.NumberValue)
	case "string":
		err = json.Unmarshal([]byte(raw), &p.StringValue)
	case "boolean":
		err = json.Unmarshal([]byte(raw), &p.BooleanValue)
	default:
		return nil, invalid
	}
	if err != nil {
		return nil, invalid
	}
	if _, err = parameterJSON(p.ConfigKey, p.StringValue, p.NumberValue, p.BooleanValue); err != nil {
		return nil, invalid
	}
	return p, nil
}

// ListParameters 分组和启停过滤只适用于已注册键，按分组展示顺序及键名稳定分页。
func (s Settings) ListParameters(ctx context.Context, in *pb.ParameterPage) (*pb.SettingParameterList, error) {
	if !settingPage(in.Page, in.PageSize, in.Keyword) {
		return nil, badSetting
	}
	source := parameterSource + ` WHERE p.config_key=ANY($1::text[]) AND ($2::bigint IS NULL OR p.group_id=$2)
 AND ($3::boolean IS NULL OR p.enabled=$3)
 AND ($4::text='' OR strpos(lower(p.config_key),lower($4))>0 OR strpos(lower(p.name),lower($4))>0)`
	args := []any{slices.Sorted(maps.Keys(parameterRules)), in.GroupId, in.Enabled, strings.TrimSpace(in.Keyword)}
	items, total, err := readSettings(ctx, s.Tx, parameterColumns, source, "g.sort_order,g.id,p.config_key,p.id", args, in.Page, in.PageSize, scanParameter)
	return &pb.SettingParameterList{Total: total, Items: items}, err
}

// GetEffectiveParameter 仅按键读出已启用参数，移动分组后不用修改调用者。
func (s Settings) GetEffectiveParameter(ctx context.Context, in *pb.ParameterLookup) (*pb.SettingParameter, error) {
	if parameterRules[in.ConfigKey] == "" {
		return nil, badSetting
	}
	return scanParameter(s.Tx.QueryRowContext(ctx, "SELECT "+parameterColumns+parameterSource+" WHERE p.config_key=$1 AND p.enabled AND g.enabled", in.ConfigKey))
}

// CreateParameter 校验明确定义的键、类型和取值后在可用分组下创建参数。
func (s Settings) CreateParameter(ctx context.Context, in *pb.NewParameter) (*pb.SettingSaved, error) {
	if !validParameterMeta(in.Name, in.Description, in.GroupId, in.Enabled) {
		return nil, badSetting
	}
	raw, err := parameterJSON(in.ConfigKey, in.StringValue, in.NumberValue, in.BooleanValue)
	if err != nil {
		return nil, err
	}
	if err = s.requireParent(ctx, configParent, *in.GroupId); err != nil {
		return nil, err
	}
	saved := &pb.SettingSaved{Id: idgen.Platform(), ChangedFields: []string{"config_key", "group_id", "name", "value_type", "config_value", "enabled"}}
	noteChange(saved, "description", in.Description != "")
	_, err = s.Tx.ExecContext(ctx, `INSERT INTO platform.sys_config(id,group_id,config_key,name,description,value_type,config_value,enabled,created_by,updated_by)
 VALUES ($1,$2,$3,$4,nullif($5,''),$6,$7::jsonb,$8,$9,$9)`, saved.Id, *in.GroupId, in.ConfigKey, in.Name, in.Description, parameterRules[in.ConfigKey], raw, *in.Enabled, in.ActorId)
	return saved, err
}

// UpdateParameter 根据原键复核类型，移动分组或重新启用时锁定并检查目标组。
func (s Settings) UpdateParameter(ctx context.Context, in *pb.EditParameter) (*pb.SettingSaved, error) {
	if in.Id == nil || !validParameterMeta(in.Name, in.Description, in.GroupId, in.Enabled) {
		return nil, badSetting
	}
	var group int64
	var key, name, description, kind, prior string
	var enabled bool
	if err := s.Tx.QueryRowContext(ctx, `SELECT group_id,config_key,name,coalesce(description,''),value_type,config_value::text,enabled
 FROM platform.sys_config WHERE id=$1 AND config_key=ANY($2::text[]) FOR UPDATE`, *in.Id, slices.Sorted(maps.Keys(parameterRules))).Scan(&group, &key, &name, &description, &kind, &prior, &enabled); err != nil {
		return nil, err
	}
	raw, err := parameterJSON(key, in.StringValue, in.NumberValue, in.BooleanValue)
	if err != nil {
		return nil, err
	}
	if group != *in.GroupId || !enabled && *in.Enabled {
		if err = s.requireParent(ctx, configParent, *in.GroupId); err != nil {
			return nil, err
		}
	}
	saved := &pb.SettingSaved{Id: *in.Id}
	noteChange(saved, "group_id", group != *in.GroupId)
	noteChange(saved, "name", name != in.Name)
	noteChange(saved, "description", description != in.Description)
	noteChange(saved, "value_type", kind != parameterRules[key])
	noteChange(saved, "config_value", prior != raw)
	noteChange(saved, "enabled", enabled != *in.Enabled)
	if len(saved.ChangedFields) == 0 {
		return saved, nil
	}
	_, err = s.Tx.ExecContext(ctx, `UPDATE platform.sys_config SET group_id=$2,name=$3,description=nullif($4,''),value_type=$5,
 config_value=$6::jsonb,enabled=$7,updated_at=statement_timestamp(),updated_by=$8 WHERE id=$1`, *in.Id, *in.GroupId, in.Name, in.Description, parameterRules[key], raw, *in.Enabled, in.ActorId)
	return saved, err
}
