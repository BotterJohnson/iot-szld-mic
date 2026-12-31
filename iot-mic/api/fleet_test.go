package main

import (
	"context"
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/config"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"google.golang.org/grpc"
)

// fleetStub 捕获管理端通过正式路由分派的设备请求。
type fleetStub struct {
	device.Device
	edit     *device.FleetUpdateRequest
	search   *device.FleetSearchRequest
	reset    *device.FleetResetRequest
	members  *device.FleetMembersRequest
	imported *device.FleetImportRequest
	history  *device.FleetHistoryRequest
}

// UpdateFleetDevice 记录实际写入的主键、角色范围和字段。
func (s *fleetStub) UpdateFleetDevice(_ context.Context, in *device.FleetUpdateRequest, _ ...grpc.CallOption) (*device.FleetResult, error) {
	s.edit = in
	return &device.FleetResult{Id: in.GetId(), ChangedFields: []string{"name"}}, nil
}

// SearchFleetDevices 返回历史主键和带前导零的设备 SN。
func (s *fleetStub) SearchFleetDevices(_ context.Context, in *device.FleetSearchRequest, _ ...grpc.CallOption) (*device.FleetPage, error) {
	s.search = in
	sn := "00002"
	return &device.FleetPage{Total: 1, Items: []*device.FleetDevice{{Id: 9007199254740993, Sn: &sn}}}, nil
}

// RemoveFleetOverride 记录从路径和查询中取得的两个独立主键。
func (s *fleetStub) RemoveFleetOverride(_ context.Context, in *device.FleetResetRequest, _ ...grpc.CallOption) (*device.FleetResult, error) {
	s.reset = in
	return &device.FleetResult{Id: in.GetId()}, nil
}

// ListFleetGroups 模拟读取无成员信息的目录，确认无参请求可正常解析。
func (s *fleetStub) ListFleetGroups(_ context.Context, _ *device.FleetDirectoryRequest, _ ...grpc.CallOption) (*device.FleetGroups, error) {
	return &device.FleetGroups{}, nil
}

// GetFleetHistory 检查分页查询默认值。
func (s *fleetStub) GetFleetHistory(_ context.Context, in *device.FleetHistoryRequest, _ ...grpc.CallOption) (*device.FleetEvents, error) {
	s.history = in
	return &device.FleetEvents{}, nil
}

// SetFleetGroups 验证显式空组列表与未提供组列表的区别。
func (s *fleetStub) SetFleetGroups(_ context.Context, in *device.FleetMembersRequest, _ ...grpc.CallOption) (*device.FleetResult, error) {
	s.members = in
	return &device.FleetResult{Id: in.GetId()}, nil
}

// ImportFleetDevices 按输入顺序返回一条成功和一条格式错误。
func (s *fleetStub) ImportFleetDevices(_ context.Context, in *device.FleetImportRequest, _ ...grpc.CallOption) (*device.FleetImportData, error) {
	s.imported = in
	id, reason := int64(12), "invalid"
	return &device.FleetImportData{Rows: []*device.FleetImportRow{{Row: 1, Id: &id}, {Row: 2, Error: &reason}}}, nil
}

// TestFleetRoutes 使用正式 HTTP 路由验证强类型解析、逐次鉴权与审计脱敏。
func TestFleetRoutes(t *testing.T) {
	const root = "/api/v1/fleet"
	p := &identity.Profile{UserId: 9, Permissions: []string{"device.read"}, ActionScopes: []*identity.GrantScope{{DeviceIds: []int64{-8}, ReadableFields: []string{"sn"}, WritableFields: []string{"name"}}}}
	users := &identityStub{session: &identity.SessionReply{Profile: p}}
	d := &fleetStub{}
	audit := &auditStub{}
	// 仅替换各下游，保留中间件和真实 HTTP 参数解析。
	app := buildHTTP(t, newGateway(testConfig(t), func(c config.Config) *svc.ServiceContext {
		return &svc.ServiceContext{Config: c, Identity: users, Device: d, Platform: audit}
	}))
	logs := captureLogs(t)
	// 检查 HTTP 状态、禁缓存以及敏感业务参数不出现在错误响应中。
	call := func(method, path, body string, want int) string {
		t.Helper()
		w := adminRequest(app, method, root+path, body)
		if w.Code != want || w.Header().Get("Cache-Control") != "no-store" || strings.Contains(w.Body.String(), "SECRET_") {
			t.Fatalf("%s 预期 %d，实际 %d 或响应不符合要求", path, want, w.Code)
		}
		return w.Body.String()
	}
	const edit = `{"fields":{"name":"SECRET_VALUE"}}`
	call("PUT", "/devices/-8", edit, 403)
	result := call("POST", "/search", `{"modelId":"0","groupIds":["1","-1"],"keyword":"00002"}`, 200)
	if d.search == nil || d.search.ModelId == nil || d.search.GetModelId() != 0 || len(d.search.GroupIds) != 2 || !strings.Contains(result, `"id":"9007199254740993"`) || !strings.Contains(result, `"sn":"00002"`) || strings.Contains(result, `"name"`) {
		t.Fatal("查询结果或主键失真")
	}
	p.Permissions = []string{"device.update"}
	call("PUT", "/devices/-8", `{"fields":{"name":"SECRET_VALUE"},"access":{"actorId":8}}`, 400)
	call("PUT", "/devices/-8", `{"fields":{"modelId":"01"}}`, 400)
	call("PUT", "/devices/-8", edit, 200)
	if d.edit.GetId() != -8 || d.edit.GetFields().GetName() != "SECRET_VALUE" || d.edit.GetAccess().GetActorId() != 9 || len(d.edit.Access.Scopes) != 1 || len(d.edit.Access.Scopes[0].WritableFields) != 1 {
		t.Fatal("未透传真实身份及同一角色的写字段")
	}
	if len(audit.records) == 0 || audit.records[len(audit.records)-1].GetResourceId() != -8 || audit.records[len(audit.records)-1].GetDeviceId() != -8 {
		t.Fatal("审计未关联设备")
	}
	p.Permissions = []string{"device.capability"}
	call("DELETE", "/devices/-8/overrides?capabilityId=0", "", 200)
	if d.reset.GetId() != -8 || d.reset.CapabilityId == nil || d.reset.GetCapabilityId() != 0 {
		t.Fatal("例外移除路径参数错误")
	}
	call("POST", "/search", "{}", 403)
	p.Permissions = []string{"device.read"}
	call("GET", "/devices/-8/history", "", 200)
	if d.history.GetPage() != 1 || d.history.GetPageSize() != 20 {
		t.Fatal("生命周期缺失默认分页")
	}
	call("POST", "/devices/-8/activation", `{"eventId":"a","reason":"test"}`, 403)
	p.Permissions = []string{"device_catalog.read"}
	call("GET", "/groups", "", 200)
	p.Permissions = []string{"device.members"}
	call("PUT", "/devices/-8/groups", `{}`, 400)
	call("PUT", "/devices/-8/groups", `{"groupIds":[]}`, 200)
	if d.members.GetId() != -8 || len(d.members.GetGroupIds()) != 0 {
		t.Fatal("未转发明确的成员清空请求")
	}
	p.Permissions = []string{"device.import"}
	raw := call("POST", "/import", `{"rows":[{"name":"样本","deviceNo":"0001"},{"name":"样本","deviceNo":"0002","modelId":"01"}]}`, 200)
	if len(d.imported.GetRows()) != 2 || d.imported.Rows[0].GetDeviceNo() != "0001" || d.imported.Rows[1].DeviceNo != nil || !strings.Contains(raw, `"row":2,"error":"invalid"`) {
		t.Fatal("导入请求未保留行序或失败原因")
	}
	if op := audit.records[len(audit.records)-1]; op.GetResourceType() != "device_import" || op.DeviceId != nil {
		t.Fatal("导入被误记为单机操作")
	}

	if strings.Contains(logs.String(), "SECRET_") {
		t.Fatal("设备属性被记录")
	}
}
