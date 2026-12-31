package main

import (
	"context"
	"encoding/json"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/config"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/rhythm"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	grpcstatus "google.golang.org/grpc/status"
	"strings"
	"testing"
)

// legacyCatalogStub 不连接真实服务，只记录管理网关转发的参数。
type legacyCatalogStub struct {
	rhythm.Rhythm
	calls int
	actor int64
	err   error
	rx    *rhythm.LegacyRxPage
	page  *rhythm.LegacyPage
	mode  *rhythm.LegacyNewMode
}

// ListLegacyModes 模拟分页查询独立设备模式的强类型 RPC。
func (s *legacyCatalogStub) ListLegacyModes(_ context.Context, in *rhythm.LegacyPage, _ ...grpc.CallOption) (*rhythm.LegacyModeList, error) {
	s.calls++
	s.actor = in.ActorId
	s.page = in
	return &rhythm.LegacyModeList{Total: 1, Items: []*rhythm.LegacyMode{{Id: 9007199254740993, Code: "004", Rate: 1, DurationMinutes: 1}}}, s.err
}

// CreateLegacyMode 模拟新增独立设备模式的强类型 RPC。
func (s *legacyCatalogStub) CreateLegacyMode(_ context.Context, in *rhythm.LegacyNewMode, _ ...grpc.CallOption) (*rhythm.LegacySaved, error) {
	s.calls++
	s.actor = in.ActorId
	s.mode = in
	return &rhythm.LegacySaved{Id: 9007199254740993, ChangedFields: []string{"enabled"}}, s.err
}

// UpdateLegacyMode 模拟修改独立设备模式的强类型 RPC。
func (s *legacyCatalogStub) UpdateLegacyMode(_ context.Context, in *rhythm.LegacyEditMode, _ ...grpc.CallOption) (*rhythm.LegacySaved, error) {
	s.calls++
	s.actor = in.ActorId
	return &rhythm.LegacySaved{Id: in.GetId(), ChangedFields: []string{"enabled"}}, s.err
}

// ListPrescriptionGroups 模拟分页查询一级处方分类的强类型 RPC。
func (s *legacyCatalogStub) ListPrescriptionGroups(_ context.Context, in *rhythm.LegacyPage, _ ...grpc.CallOption) (*rhythm.LegacyGroupList, error) {
	s.calls++
	s.actor = in.ActorId
	return &rhythm.LegacyGroupList{Total: 0}, s.err
}

// CreatePrescriptionGroup 模拟新增一级处方分类的强类型 RPC。
func (s *legacyCatalogStub) CreatePrescriptionGroup(_ context.Context, in *rhythm.LegacyNewGroup, _ ...grpc.CallOption) (*rhythm.LegacySaved, error) {
	s.calls++
	s.actor = in.ActorId
	return &rhythm.LegacySaved{Id: 9007199254740993, ChangedFields: []string{"enabled"}}, s.err
}

// UpdatePrescriptionGroup 模拟修改一级处方分类的强类型 RPC。
func (s *legacyCatalogStub) UpdatePrescriptionGroup(_ context.Context, in *rhythm.LegacyEditGroup, _ ...grpc.CallOption) (*rhythm.LegacySaved, error) {
	s.calls++
	s.actor = in.ActorId
	return &rhythm.LegacySaved{Id: in.GetId(), ChangedFields: []string{"enabled"}}, s.err
}

// ListLegacyPrescriptions 模拟分页查询二级处方的强类型 RPC。
func (s *legacyCatalogStub) ListLegacyPrescriptions(_ context.Context, in *rhythm.LegacyRxPage, _ ...grpc.CallOption) (*rhythm.LegacyRxList, error) {
	s.calls++
	s.actor = in.ActorId
	s.rx = in
	return &rhythm.LegacyRxList{Total: 1, Items: []*rhythm.LegacyRx{{Id: 90, GroupId: in.GetGroupId(), GroupEnabled: false, ProtocolValue: 4, Rate: 32, DurationMinutes: 9}}}, s.err
}

// CreateLegacyPrescription 模拟新增二级处方的强类型 RPC。
func (s *legacyCatalogStub) CreateLegacyPrescription(_ context.Context, in *rhythm.LegacyNewRx, _ ...grpc.CallOption) (*rhythm.LegacySaved, error) {
	s.calls++
	s.actor = in.ActorId
	return &rhythm.LegacySaved{Id: 9007199254740993, ChangedFields: []string{"enabled"}}, s.err
}

// UpdateLegacyPrescription 模拟修改二级处方的强类型 RPC。
func (s *legacyCatalogStub) UpdateLegacyPrescription(_ context.Context, in *rhythm.LegacyEditRx, _ ...grpc.CallOption) (*rhythm.LegacySaved, error) {
	s.calls++
	s.actor = in.ActorId
	return &rhythm.LegacySaved{Id: in.GetId(), ChangedFields: []string{"enabled"}}, s.err
}

// TestRhythmLegacyRoutes 通过正式路由核对独立动作权限、稳定主键、必传零值和操作审计。
func TestRhythmLegacyRoutes(t *testing.T) {
	const root = "/api/v1/rhythm/"
	const modes = root + "device-modes"
	const groups = root + "prescription-groups"
	const rx = root + "prescriptions"
	const read = "rhythm_legacy.read"
	const write = "rhythm_legacy.write"
	p := &identity.Profile{UserId: 17, Permissions: []string{read}}
	auth := &identityStub{session: &identity.SessionReply{Profile: p}}
	audits := &auditStub{}
	d := &legacyCatalogStub{}
	// 保留真实身份与审计中间件，仅替换下游客户端。
	app := buildHTTP(t, newGateway(testConfig(t), func(c config.Config) *svc.ServiceContext {
		return &svc.ServiceContext{Config: c, Identity: auth, Rhythm: d, Platform: audits}
	}))
	logs := captureLogs(t)
	// 不把内部错误和输入原文暴露给调用者。
	call := func(method, path, body string, want int) string {
		t.Helper()
		w := adminRequest(app, method, path, body)
		var got status.Response[json.RawMessage]
		if w.Code != want || json.Unmarshal(w.Body.Bytes(), &got) != nil || got.TraceID == "" || strings.Contains(w.Body.String(), "SECRET_") {
			t.Fatalf("%s %s 预期 %d 实际 %d，或追踪和脱敏错误", method, path, want, w.Code)
		}
		if want == 200 && got.Code != 0 || want != 200 && (got.Code != want || string(got.Data) != "null") {
			t.Fatal("失败响应格式错误")
		}
		return string(got.Data)
	}
	const fields = `"name":"SECRET_NAME","sortOrder":0,"enabled":false`
	const settings = `"protocolValue":0,"rate":0,"durationMinutes":2`
	const newMode = `{"code":"M1",` + fields + `,` + settings + `}`
	call("POST", modes, newMode, 403)
	call("GET", modes+"?page=0", "", 400)
	call("GET", groups+"?enabled=", "", 400)
	call("GET", rx+"?groupId=01", "", 400)
	call("GET", rx+"?levelId=1", "", 400)
	if d.calls != 0 {
		t.Fatal("错误参数或权限失败仍调用下游")
	}
	if data := call("GET", modes+"?enabled=false", "", 200); !strings.Contains(data, `"id":"9007199254740993"`) || d.page == nil || d.page.Page != 1 || d.page.PageSize != 20 || d.page.Enabled == nil || *d.page.Enabled || d.actor != 17 {
		t.Fatal("主键、分页、启用状态或主体错误")
	}
	if data := call("GET", groups, "", 200); !strings.Contains(data, `"items":[]`) {
		t.Fatal("空分类应返回空数组")
	}
	if data := call("GET", rx+"?groupId=0", "", 200); d.rx.GroupId == nil || !strings.Contains(data, `"groupId":"0"`) || !strings.Contains(data, `"rate":32`) {
		t.Fatal("处方分类零主键或频率错误")
	}
	p.Permissions = []string{write}
	call("GET", rx, "", 403)
	before := d.calls
	call("POST", rx, `{"code":"P",`+fields+`,`+settings+`}`, 400)
	call("POST", modes, `{"code":"P",`+fields+`,"protocolValue":1,"durationMinutes":12}`, 400)
	call("POST", modes, `{"code":"P",`+fields+`,`+settings+`,"icon":"https://invalid.test/secret"}`, 400)
	call("PUT", modes+"/0", newMode, 400)
	if before != d.calls {
		t.Fatal("错误输入进入律动服务")
	}
	// 写入只审计服务端变更字段；更新保留历史零值与负主键。
	for _, tc := range []struct {
		method, path, body, resource string
		id                           int64
	}{
		{"POST", modes, newMode, "rhythm_device_mode", 9007199254740993},
		{"PUT", modes + "/-9", "{" + fields + "," + settings + "}", "rhythm_device_mode", -9},
		{"POST", groups, `{"code":"G",` + fields + "}", "rhythm_prescription_group", 9007199254740993},
		{"PUT", groups + "/0", "{" + fields + "}", "rhythm_prescription_group", 0},
		{"POST", rx, `{"code":"R","groupId":"0",` + fields + "," + settings + "}", "rhythm_prescription", 9007199254740993},
		{"PUT", rx + "/8", `{"groupId":"-1",` + fields + "," + settings + "}", "rhythm_prescription", 8},
	} {
		count := len(audits.records)
		call(tc.method, tc.path, tc.body, 200)
		if len(audits.records) != count+1 {
			t.Fatal("未逐次登记审计")
		}
		op := audits.records[count]
		if op.ResourceType != tc.resource || op.ResourceId == nil || *op.ResourceId != tc.id || op.GetUserId() != 17 || op.Action != write || len(op.ChangedFields) != 1 || op.ChangedFields[0] != "enabled" {
			t.Fatal("审计字段错误")
		}
	}
	if d.mode == nil || d.mode.ProtocolValue == nil || d.mode.GetProtocolValue() != 0 || d.mode.Rate == nil || d.mode.Enabled == nil || d.mode.GetEnabled() {
		t.Fatal("未区分零值与缺省")
	}
	d.err = grpcstatus.Error(codes.DeadlineExceeded, "SECRET_DB")
	before = d.calls
	call("POST", modes, newMode, 504)
	if d.calls != before+1 || audits.records[len(audits.records)-1].ReasonCode != "outcome_unknown" {
		t.Fatal("超时不应重试或记录为成功")
	}
	p.Permissions = nil
	call("POST", modes, newMode, 403)
	if d.calls != before+1 || strings.Contains(logs.String(), "SECRET_") {
		t.Fatal("权限收回未生效或泄露了输入")
	}
}
