package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/config"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	grpcstatus "google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

// settingsStub 使用强类型记录各动作的身份和分页过滤项。
type settingsStub struct {
	auditStub
	calls    int
	actor    int64
	items    *platform.DictionaryItemPage
	newParam *platform.NewParameter
	failure  error
}

// ListDictTypes 模拟分页检索字典类型。
func (s *settingsStub) ListDictTypes(_ context.Context, in *platform.SettingPage, _ ...grpc.CallOption) (*platform.SettingDictTypeList, error) {
	s.calls++
	s.actor = in.ActorId

	return &platform.SettingDictTypeList{}, s.failure
}

// CreateDictType 模拟新增字典类型。
func (s *settingsStub) CreateDictType(_ context.Context, in *platform.NewDictType, _ ...grpc.CallOption) (*platform.SettingSaved, error) {
	s.calls++
	s.actor = in.ActorId

	return &platform.SettingSaved{Id: 9007199254740993, ChangedFields: []string{"enabled"}}, s.failure
}

// UpdateDictType 模拟修改或启停字典类型。
func (s *settingsStub) UpdateDictType(_ context.Context, in *platform.EditDictType, _ ...grpc.CallOption) (*platform.SettingSaved, error) {
	s.calls++
	s.actor = in.ActorId

	return &platform.SettingSaved{Id: in.GetId(), ChangedFields: []string{"enabled"}}, s.failure
}

// ListDictItems 模拟分页检索字典条目。
func (s *settingsStub) ListDictItems(_ context.Context, in *platform.DictionaryItemPage, _ ...grpc.CallOption) (*platform.SettingDictItemList, error) {
	s.calls++
	s.actor = in.ActorId
	s.items = in

	return &platform.SettingDictItemList{}, s.failure
}

// CreateDictItem 模拟新增字典条目。
func (s *settingsStub) CreateDictItem(_ context.Context, in *platform.NewDictItem, _ ...grpc.CallOption) (*platform.SettingSaved, error) {
	s.calls++
	s.actor = in.ActorId

	return &platform.SettingSaved{Id: 9007199254740993, ChangedFields: []string{"enabled"}}, s.failure
}

// UpdateDictItem 模拟修改或启停字典条目。
func (s *settingsStub) UpdateDictItem(_ context.Context, in *platform.EditDictItem, _ ...grpc.CallOption) (*platform.SettingSaved, error) {
	s.calls++
	s.actor = in.ActorId

	return &platform.SettingSaved{Id: in.GetId(), ChangedFields: []string{"enabled"}}, s.failure
}

// ListConfigGroups 模拟分页检索参数分组。
func (s *settingsStub) ListConfigGroups(_ context.Context, in *platform.SettingPage, _ ...grpc.CallOption) (*platform.SettingConfigGroupList, error) {
	s.calls++
	s.actor = in.ActorId

	return &platform.SettingConfigGroupList{}, s.failure
}

// CreateConfigGroup 模拟新增参数分组。
func (s *settingsStub) CreateConfigGroup(_ context.Context, in *platform.NewConfigGroup, _ ...grpc.CallOption) (*platform.SettingSaved, error) {
	s.calls++
	s.actor = in.ActorId

	return &platform.SettingSaved{Id: 9007199254740993, ChangedFields: []string{"enabled"}}, s.failure
}

// UpdateConfigGroup 模拟修改或启停参数分组。
func (s *settingsStub) UpdateConfigGroup(_ context.Context, in *platform.EditConfigGroup, _ ...grpc.CallOption) (*platform.SettingSaved, error) {
	s.calls++
	s.actor = in.ActorId

	return &platform.SettingSaved{Id: in.GetId(), ChangedFields: []string{"enabled"}}, s.failure
}

// ListParameters 模拟分页检索系统参数。
func (s *settingsStub) ListParameters(_ context.Context, in *platform.ParameterPage, _ ...grpc.CallOption) (*platform.SettingParameterList, error) {
	s.calls++
	s.actor = in.ActorId

	return &platform.SettingParameterList{}, s.failure
}

// CreateParameter 模拟新增系统参数。
func (s *settingsStub) CreateParameter(_ context.Context, in *platform.NewParameter, _ ...grpc.CallOption) (*platform.SettingSaved, error) {
	s.calls++
	s.actor = in.ActorId

	s.newParam = in
	return &platform.SettingSaved{Id: 9007199254740993, ChangedFields: []string{"enabled"}}, s.failure
}

// UpdateParameter 模拟修改或启停系统参数。
func (s *settingsStub) UpdateParameter(_ context.Context, in *platform.EditParameter, _ ...grpc.CallOption) (*platform.SettingSaved, error) {
	s.calls++
	s.actor = in.ActorId

	return &platform.SettingSaved{Id: in.GetId(), ChangedFields: []string{"enabled"}}, s.failure
}

// ListDictOptions 模拟分页查询可选字典条目。
func (s *settingsStub) ListDictOptions(_ context.Context, in *platform.DictionaryOptionsQuery, _ ...grpc.CallOption) (*platform.SettingDictItemList, error) {
	s.calls++
	s.actor = in.ActorId

	return &platform.SettingDictItemList{Total: 1, Items: []*platform.SettingDictItem{{Id: -1, Label: "正常", Enabled: true, TypeEnabled: true}}}, s.failure
}

// ResolveDictHistory 模拟回显历史字典值。
func (s *settingsStub) ResolveDictHistory(_ context.Context, in *platform.DictionaryHistoryQuery, _ ...grpc.CallOption) (*platform.SettingDictItem, error) {
	s.calls++
	s.actor = in.ActorId

	return &platform.SettingDictItem{Id: -1, TypeId: 0, Value: in.Value, Label: "合成标签"}, s.failure
}

// GetEffectiveParameter 模拟按键读取有效参数。
func (s *settingsStub) GetEffectiveParameter(_ context.Context, in *platform.ParameterLookup, _ ...grpc.CallOption) (*platform.SettingParameter, error) {
	s.calls++
	s.actor = in.ActorId

	return &platform.SettingParameter{Id: 9007199254740993, GroupId: -9, ConfigKey: in.ConfigKey, ValueType: "boolean", BooleanValue: proto.Bool(false), Enabled: true, GroupEnabled: true}, s.failure
}

// TestPlatformSettingsRoutes 使用实际网关路由验证授权、字段类型、稳定标识和操作审计。
func TestPlatformSettingsRoutes(t *testing.T) {
	const dictRead, dictWrite, configRead, configWrite = "platform_dict.read", "platform_dict.write", "platform_config.read", "platform_config.write"
	profile := &identity.Profile{UserId: 8, Permissions: []string{dictRead}, RoleIds: []int64{4}}
	auth := &identityStub{session: &identity.SessionReply{Profile: profile}}
	stub := &settingsStub{}
	// 除 RPC 外沿用真实认证、严格解码和审计链。
	app := buildHTTP(t, newGateway(testConfig(t), func(c config.Config) *svc.ServiceContext {
		return &svc.ServiceContext{Config: c, Identity: auth, Platform: stub}
	}))
	logs := captureLogs(t)
	// 失败时只报告路径和状态，避免回显正文。
	call := func(method, path, body string, want int) string {
		t.Helper()
		w := adminRequest(app, method, "/api/v1/platform/"+path, body)
		var got status.Response[json.RawMessage]
		if w.Code != want || json.Unmarshal(w.Body.Bytes(), &got) != nil || got.TraceID == "" || strings.Contains(w.Body.String(), "SENSITIVE_") {
			t.Fatalf("%s %s 状态 %d，预期 %d 或追踪脱敏失败", method, path, w.Code, want)
		}
		return string(got.Data)
	}
	call("GET", "configs", "", 403)
	call("POST", "dict-types", "{}", 403)
	call("GET", "dict-types?unknown=1", "", 400)
	call("GET", "dict-items?typeId=01", "", 400)
	call("GET", "dict-options?code=test&pageSize=101", "", 400)
	call("GET", "dict-history?code=a&code=b&value=ok", "", 400)
	if stub.calls != 0 {
		t.Fatal("未授权或错误参数进入服务")
	}
	call("GET", "dict-types", "", 200)
	call("GET", "dict-items?typeId=0&enabled=false", "", 200)
	if stub.actor != 8 || stub.items.TypeId == nil || *stub.items.TypeId != 0 || stub.items.Enabled == nil || *stub.items.Enabled || stub.items.Page != 1 || stub.items.PageSize != 20 {
		t.Fatal("默认分页或零值丢失")
	}
	if !strings.Contains(call("GET", "dict-options?code=test", "", 200), "正常") {
		t.Fatal("未返回选项")
	}
	if !strings.Contains(call("GET", "dict-history?code=test&value=ok", "", 200), `"id":"-1"`) {
		t.Fatal("历史主键错误")
	}
	profile.Permissions = []string{configRead}
	call("GET", "dict-types", "", 403)
	call("POST", "configs", "{}", 403)
	call("GET", "config-groups", "", 200)
	call("GET", "configs?groupId=-9", "", 200)
	got := call("GET", "effective-config?configKey=display.compact", "", 200)
	if !strings.Contains(got, `"booleanValue":false`) || !strings.Contains(got, `"id":"9007199254740993"`) {
		t.Fatal("布尔假值或大整数丢失")
	}
	profile.Permissions = []string{configWrite}
	call("GET", "configs", "", 403)
	call("POST", "dict-items", "{}", 403)
	const cfg = `"groupId":"0","name":"合成","enabled":false`
	const size = `"configKey":"display.size",` + cfg
	before := stub.calls
	for _, extra := range []string{`"numberValue":"25"`, `"numberValue":null`, `"numberValue":25,"booleanValue":false`, `"actorId":"7"`, `"numberValue":25,"numberValue":26`} {
		call("POST", "configs", "{"+size+","+extra+"}", 400)
	}
	call("PUT", "configs/-1", "{"+size+`,"numberValue":25}`, 400)
	if before != stub.calls {
		t.Fatal("非法类型或覆盖字段进入平台")
	}
	const base = `"name":"SENSITIVE_NAME","sortOrder":0,"enabled":false`
	const item = `"label":"正常","sortOrder":0,"enabled":true`
	for _, tc := range []struct {
		permission, method, path, body, resource string
		id                                       int64
	}{
		{dictWrite, "POST", "dict-types", `{"code":"test",` + base + "}", "dict_type", 9007199254740993},
		{dictWrite, "PUT", "dict-types/0", "{" + base + "}", "dict_type", 0},
		{dictWrite, "POST", "dict-items", `{"typeId":"0","value":"ok",` + item + "}", "dict_item", 9007199254740993},
		{dictWrite, "PUT", "dict-items/-1", "{" + item + "}", "dict_item", -1},
		{configWrite, "POST", "config-groups", `{"code":"test",` + base + "}", "config_group", 9007199254740993},
		{configWrite, "PUT", "config-groups/0", "{" + base + "}", "config_group", 0},
		{configWrite, "POST", "configs", "{" + size + `,"numberValue":25}`, "config", 9007199254740993},
		{configWrite, "PUT", "configs/-1", "{" + cfg + `,"booleanValue":false}`, "config", -1},
	} {
		profile.Permissions = []string{tc.permission}
		n := len(stub.records)
		call(tc.method, tc.path, tc.body, 200)
		if len(stub.records) != n+1 {
			t.Fatal("缺少审计")
		}
		event := stub.records[n]
		if event.GetUserId() != 8 || event.Action != tc.permission || event.ResourceType != tc.resource || event.ResourceId == nil || *event.ResourceId != tc.id || len(event.ChangedFields) != 1 || event.ChangedFields[0] != "enabled" {
			t.Fatal("审计目标或变更不正确")
		}
	}
	if stub.newParam.GetNumberValue() != 25 || stub.newParam.GroupId == nil || stub.newParam.Enabled == nil || *stub.newParam.Enabled {
		t.Fatal("参数值未按原类型转发")
	}
	stub.failure = grpcstatus.Error(codes.FailedPrecondition, "SENSITIVE_CONFLICT")
	call("POST", "configs", "{"+size+`,"numberValue":25}`, 409)
	if strings.Contains(logs.String(), "SENSITIVE_") {
		t.Fatal("日志包含请求或下游错误原文")
	}
}
