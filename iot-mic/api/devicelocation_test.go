package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/config"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	grpcstatus "google.golang.org/grpc/status"
)

// locationDevice 为正式 HTTP 路由提供受控定位结果。
type locationDevice struct {
	device.Device
	last      *device.LocationMapQuery
	requested *device.LocationManual
	policy    *device.LocationNewPolicy
	err       error
}

// ListLatestLocations 保存本次过滤和角色参数，返回一个未定位设备。
func (d *locationDevice) ListLatestLocations(_ context.Context, in *device.LocationMapQuery, _ ...grpc.CallOption) (*device.LocationMap, error) {
	d.last = in
	return &device.LocationMap{Total: 1, Items: []*device.LocationLatest{{DeviceId: -1}}}, d.err
}

// RequestLocation 仅记录定位动作并模拟结果待核实。
func (d *locationDevice) RequestLocation(_ context.Context, in *device.LocationManual, _ ...grpc.CallOption) (*device.LocationTask, error) {
	d.requested = in
	return &device.LocationTask{Id: 9007199254740993, DeviceId: in.Id, Status: "running", Reason: "outcome_unknown", RequestId: in.RequestId}, d.err
}

// CreateLocationPolicy 记录显式零预算与停用开关。
func (d *locationDevice) CreateLocationPolicy(_ context.Context, in *device.LocationNewPolicy, _ ...grpc.CallOption) (*device.LocationSaved, error) {
	d.policy = in
	return &device.LocationSaved{Id: 9007199254740993}, d.err
}

// TestDeviceLocationRoutes 逐次验证位置权限、参数来源、写审计和稳定错误响应。
func TestDeviceLocationRoutes(t *testing.T) {
	p := &identity.Profile{UserId: 22, Permissions: []string{"device.read"}, ActionScopes: []*identity.GrantScope{{DeviceIds: []int64{-1}}}}
	id := &identityStub{session: &identity.SessionReply{Profile: p}}
	d, audit := &locationDevice{}, &auditStub{}
	// 保留实际 HTTP 网关路由和鉴权流程。
	app := buildHTTP(t, newGateway(testConfig(t), func(c config.Config) *svc.ServiceContext {
		return &svc.ServiceContext{Config: c, Identity: id, Device: d, Platform: audit}
	}))
	logs := captureLogs(t)
	// 校验最外层响应的状态、追踪、禁缓存和脱敏。
	call := func(method, path, body string, want int) string {
		t.Helper()
		w := adminRequest(app, method, "/api/v1/device-location/"+path, body)
		var out status.Response[json.RawMessage]
		if w.Code != want || json.Unmarshal(w.Body.Bytes(), &out) != nil || out.TraceID == "" || w.Header().Get("Cache-Control") != "no-store" || strings.Contains(w.Body.String(), "SECRET_") {
			t.Fatalf("定位 %s 状态或响应不符，预期 %d 实际 %d", path, want, w.Code)
		}
		return string(out.Data)
	}
	call("GET", "latest", "", 403)
	p.Permissions = []string{"location.read"}
	call("GET", "latest?deviceId=01", "", 400)
	call("GET", "latest?all=true", "", 400)
	call("GET", "latest?pageSize=101", "", 400)
	if d.last != nil {
		t.Fatal("越权或错误输入触发了设备查询")
	}
	data := call("GET", "latest?deviceId=-1", "", 200)
	if d.last.GetDeviceId() != -1 || d.last.GetAccess().GetActorId() != 22 || len(d.last.GetAccess().Scopes) != 1 || d.last.Page != 1 || d.last.PageSize != 20 || !strings.Contains(data, `"deviceId":"-1"`) || strings.Contains(data, `"point"`) {
		t.Fatal("定位范围、分页或无位置设备展示错误")
	}
	for path, part := range map[string]string{
		"devices/-1/setting":                 `"policyId":"81"`,
		"devices/-1/tasks?requestId=req-1":   `"requestId":"req-1"`,
		"devices/-1/calendar":                `"planned":1`,
		"reviews?deviceId=-1&status=pending": `"current":{"id":"3"`,
	} {
		if body := call("GET", path, "", 200); !strings.Contains(body, part) {
			t.Fatalf("路由 %s 未按约定返回数据", path)
		}
	}
	call("GET", "policies", "", 403)
	call("POST", "devices/-1/tasks", `{"requestId":"req-1"}`, 403)
	call("PUT", "devices/-1/setting", `{"policyId":"81","enabled":false}`, 403)
	call("PUT", "reviews/5", `{"status":"unchanged","note":"位置未变"}`, 403)
	p.Permissions = []string{"location.configure"}
	call("PUT", "devices/-1/setting", `{"policyId":"81","enabled":false,"nextAt":1}`, 400)
	call("PUT", "devices/-1/setting", `{"policyId":"81","enabled":false}`, 200)
	p.Permissions = []string{"location.review"}
	call("PUT", "reviews/5", `{"status":"pending"}`, 400)
	call("PUT", "reviews/5", `{"status":"unchanged","note":"位置未变"}`, 200)
	p.Permissions = []string{"location_policy.read"}
	if body := call("GET", "policies", "", 200); !strings.Contains(body, `"monthlyUsed":3`) {
		t.Fatal("当前月额度统计丢失")
	}

	p.Permissions = []string{"location.request"}
	call("POST", "devices/-1/tasks", `{"requestId":"req-1","actorId":"0"}`, 400)
	data = call("POST", "devices/-1/tasks", `{"requestId":"req-1"}`, 200)
	if d.requested.GetId() != -1 || !strings.Contains(data, `"id":"9007199254740993"`) || !strings.Contains(data, "outcome_unknown") || len(audit.records) == 0 || audit.records[len(audit.records)-1].Action != "location.request" {
		t.Fatal("手动定位记录或审计不正确")
	}
	d.err = grpcstatus.Error(codes.FailedPrecondition, "SECRET_PROVIDER")
	call("POST", "devices/-1/tasks", `{"requestId":"req-2"}`, 409)
	d.err = nil
	p.Permissions = []string{"location_policy.write"}
	call("POST", "policies", `{"name":"策略","queryMode":"cell","intervalDays":2,"maxIntervalDays":3}`, 400)
	call("POST", "policies", `{"name":"策略","queryMode":"cell","intervalDays":2,"maxIntervalDays":3,"enabled":false,"monthlyLimit":0}`, 200)
	call("PUT", "policies/81", `{"name":"策略","queryMode":"cell","intervalDays":2,"maxIntervalDays":3,"enabled":false,"monthlyLimit":0}`, 200)
	if d.policy == nil || d.policy.MonthlyLimit == nil || d.policy.Enabled == nil || strings.Contains(logs.String(), "SECRET_") {
		t.Fatal("显式零预算或停用开关丢失，或下游错误泄露")
	}
}

// ListLocationPolicies 返回含当前月已用次数的策略供分页核验。
func (d *locationDevice) ListLocationPolicies(_ context.Context, _ *device.LocationPage, _ ...grpc.CallOption) (*device.LocationPolicies, error) {
	return &device.LocationPolicies{Total: 1, Items: []*device.LocationPolicy{{Id: 81, MonthlyUsed: 3}}}, d.err
}

// UpdateLocationPolicy 仅回显本次更新的策略主键。
func (d *locationDevice) UpdateLocationPolicy(_ context.Context, in *device.LocationEditPolicy, _ ...grpc.CallOption) (*device.LocationSaved, error) {
	return &device.LocationSaved{Id: in.Id}, d.err
}

// GetLocationSetting 保留设备上的显式关闭与空下次计划。
func (d *locationDevice) GetLocationSetting(_ context.Context, in *device.LocationDevice, _ ...grpc.CallOption) (*device.LocationSetting, error) {
	policyID := int64(81)
	return &device.LocationSetting{DeviceId: in.Id, PolicyId: &policyID, PolicyEnabled: true}, d.err
}

// SetLocationSetting 检查字符串策略主键与未传计划时间的转换。
func (d *locationDevice) SetLocationSetting(_ context.Context, in *device.LocationSet, _ ...grpc.CallOption) (*device.LocationSaved, error) {
	if in.PolicyId != 81 || in.NextAt != nil || in.Enabled == nil || *in.Enabled {
		return nil, grpcstatus.Error(codes.InvalidArgument, "单机设置错误")
	}
	return &device.LocationSaved{Id: in.Id}, d.err
}

// ListLocationTasks 回传明确失败的原请求记录。
func (d *locationDevice) ListLocationTasks(_ context.Context, in *device.LocationTaskQuery, _ ...grpc.CallOption) (*device.LocationTasks, error) {
	return &device.LocationTasks{Total: 1, Items: []*device.LocationTask{{Id: 7, DeviceId: in.Id, RequestId: in.RequestId, Status: "failed", Reason: "provider_rejected"}}}, d.err
}

// GetLocationCalendar 提供明日计划，默认过去各天无实测。
func (d *locationDevice) GetLocationCalendar(_ context.Context, _ *device.LocationDevice, _ ...grpc.CallOption) (*device.LocationCalendar, error) {
	days := make([]*device.LocationDay, 90)
	for i := range days {
		days[i] = &device.LocationDay{}
	}
	days[46].Planned = 1
	return &device.LocationCalendar{Days: days}, d.err
}

// ListLocationReviews 保留前后定位证据和同设备过滤条件。
func (d *locationDevice) ListLocationReviews(_ context.Context, in *device.LocationReviewQuery, _ ...grpc.CallOption) (*device.LocationReviews, error) {
	item := &device.LocationReview{Id: 5, DeviceId: in.GetDeviceId(), Status: in.Status, Previous: &device.LocationPoint{Id: 2}, Current: &device.LocationPoint{Id: 3}}
	return &device.LocationReviews{Total: 1, Items: []*device.LocationReview{item}}, d.err
}

// DecideLocationReview 确认提交的结论和备注均送到独立动作。
func (d *locationDevice) DecideLocationReview(_ context.Context, in *device.LocationDecision, _ ...grpc.CallOption) (*device.LocationSaved, error) {
	if in.Status != "unchanged" || in.Note != "位置未变" {
		return nil, grpcstatus.Error(codes.InvalidArgument, "复核输入错误")
	}
	return &device.LocationSaved{Id: in.Id}, d.err
}
