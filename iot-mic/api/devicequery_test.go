package main

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"slices"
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

// queryIdentity 复用登录替身，在同一会话中切换角色的设备读取范围。
type queryIdentity struct {
	identityStub
	grant        *identity.GrantScope
	failureScope error
}

// GetDeviceReadScope 仅接受会话主体，拒绝伪造的操作者请求头。
func (i *queryIdentity) GetDeviceReadScope(_ context.Context, req *identity.GetDeviceReadScopeRequest, _ ...grpc.CallOption) (*identity.GetGrantScopeReply, error) {
	if req.ActorId != 9 {
		return nil, status.ErrForbidden
	}
	if i.grant == nil {
		return &identity.GetGrantScopeReply{}, nil
	}
	return &identity.GetGrantScopeReply{Scopes: []*identity.GrantScope{i.grant}}, i.failureScope
}

// queryDevices 捕获两条正式路由发给设备服务的范围和检索条件。
type queryDevices struct {
	device.Device
	list    *device.ListDevicesRequest
	get     *device.GetDeviceRequest
	detail  *device.DeviceDetail
	failure error
}

// ListDevices 模拟只返回可见序列号的设备列表。
func (d *queryDevices) ListDevices(_ context.Context, req *device.ListDevicesRequest, _ ...grpc.CallOption) (*device.ListDevicesResponse, error) {
	d.list = req
	return &device.ListDevicesResponse{Total: 1, Items: []*device.GrantDevice{{Id: -8, Sn: &req.Keyword}}}, d.failure
}

// GetDevice 返回受控的快照，允许测试缺报、隐藏与读取失败。
func (d *queryDevices) GetDevice(_ context.Context, req *device.GetDeviceRequest, _ ...grpc.CallOption) (*device.DeviceDetail, error) {
	d.get = req
	return d.detail, d.failure
}

// TestDeviceQueryRoutes 经正式 HTTP 路由核验逐次授权、标识保真及缺报和无权字段的区别。
func TestDeviceQueryRoutes(t *testing.T) {
	profile := &identity.Profile{UserId: 9, Permissions: []string{"device.read"}}
	id := &queryIdentity{grant: &identity.GrantScope{DeviceIds: []int64{-8}, ReadableFields: []string{"sn"}}}
	id.session = &identity.SessionReply{Profile: profile}
	d := &queryDevices{}
	// 注入测试下游，保留网关的鉴权、路径绑定和统一错误处理。
	app := buildHTTP(t, newGateway(testConfig(t), func(c config.Config) *svc.ServiceContext {
		return &svc.ServiceContext{Config: c, Identity: id, Device: d}
	}))
	logs := captureLogs(t)
	const list = "/api/v1/devices"
	const detail = list + "/-8"
	// 同一令牌逐次请求，校验响应追踪、禁缓存和错误脱敏。
	query := func(path string, want int) string {
		t.Helper()
		w := adminRequest(app, "GET", path, "")
		var envelope status.Response[json.RawMessage]
		if w.Code != want || json.Unmarshal(w.Body.Bytes(), &envelope) != nil ||
			envelope.TraceID == "" || w.Header().Get("Cache-Control") != "no-store" ||
			strings.Contains(w.Body.String(), "SECRET_") {
			t.Fatalf("%s 预期 %d，实际 %d，或响应头、追踪、脱敏异常", path, want, w.Code)
		}
		if want == 200 && envelope.Code != 0 || want != 200 && (envelope.Code != want || string(envelope.Data) != "null") {
			t.Fatalf("%s 业务响应与状态码不符", path)
		}
		return string(envelope.Data)
	}
	// 检查网关每次转交的范围均来自最新授权。
	checkScope := func(scopes []*device.GrantDeviceScope) {
		t.Helper()
		if len(scopes) != 1 || scopes[0].All || !slices.Equal(scopes[0].DeviceIds, id.grant.DeviceIds) ||
			!slices.Equal(scopes[0].ReadableFields, id.grant.ReadableFields) {
			t.Fatal("未按本次角色范围及字段查询设备")
		}
	}
	w := httptest.NewRecorder()
	app.Serve(w, httptest.NewRequest("GET", list, nil))
	if w.Code != 401 || len(id.actions) != 0 {
		t.Fatal("无凭据请求应在网关被拒绝")
	}
	for _, path := range []string{list + "?all=true", list + "?keyword=1&keyword=2", list + "?page=0", list + "?pageSize=101", list + "/01", detail + "?id=1"} {
		query(path, 400)
	}
	query("/api/v1/identity/device-options", 403)
	if d.get != nil || d.list != nil {
		t.Fatal("非法参数或授权候选接口触发了设备查询")
	}
	page := query(list+"?keyword=00012", 200)
	checkScope(d.list.GetScopes())
	if d.list.Page != 1 || d.list.PageSize != 20 || d.list.Keyword != "00012" ||
		!strings.Contains(page, `"total":1`) || !strings.Contains(page, `"id":"-8"`) ||
		!strings.Contains(page, `"sn":"00012"`) || strings.Contains(page, "deviceNo") || strings.Contains(page, "name") {
		t.Fatal("设备列表分页、前导零或字段隐藏异常")
	}
	id.grant.ReadableFields = []string{"last_heartbeat_at", "firmware_version"}
	d.detail = &device.DeviceDetail{Id: -8, CanReadHeartbeat: true, CanReadFirmware: true}
	missing := query(detail, 200)
	checkScope(d.get.GetScopes())
	if d.get.Id != -8 || !strings.Contains(missing, `"id":"-8"`) ||
		!strings.Contains(missing, `"lastHeartbeatAt":null`) || !strings.Contains(missing, `"firmwareVersion":null`) {
		t.Fatal("可读但未上报的心跳和固件必须明确返回 null")
	}
	id.grant.ReadableFields = []string{"firmware_version"}
	version := "0007"
	d.detail = &device.DeviceDetail{Id: -8, CanReadFirmware: true, FirmwareVersion: &version}
	visible := query(detail, 200)
	checkScope(d.get.GetScopes())
	if strings.Contains(visible, "lastHeartbeatAt") || !strings.Contains(visible, `"firmwareVersion":"0007"`) {
		t.Fatal("撤销心跳读取权限后仍显示该字段，或固件版本丢失前导零")
	}
	// 主键不符的下游响应不得被展示，时间零值也不能与缺报混淆。
	d.detail.Id = 0
	query(detail, 503)
	d.detail.Id = -8
	zero := int64(0)
	id.grant.ReadableFields = []string{"last_heartbeat_at"}
	d.detail = &device.DeviceDetail{Id: -8, CanReadHeartbeat: true, LastHeartbeatAt: &zero}
	if data := query(detail, 200); !strings.Contains(data, `"lastHeartbeatAt":0`) || strings.Contains(data, "firmwareVersion") {
		t.Fatal("心跳时间零值或固件字段权限不符")
	}
	// 仅撤销范围时，列表必须是空数组，详情与设备不存在使用相同的状态码。
	grant := id.grant
	id.grant, d.list, d.get = nil, nil, nil
	if data := query(list, 200); !strings.Contains(data, `"items":[]`) || !strings.Contains(data, `"total":0`) {
		t.Fatal("无范围时不得返回其他设备")
	}
	query(detail, 404)
	if d.list != nil || d.get != nil {
		t.Fatal("空范围不应再请求设备服务")
	}
	id.grant = grant
	d.failure = grpcstatus.Error(codes.NotFound, "SECRET_DEVICE")
	query(detail, 404)
	d.failure = grpcstatus.Error(codes.DeadlineExceeded, "SECRET_TIMEOUT")
	query(list+"?keyword=SECRET_QUERY", 504)
	d.get, d.list = nil, nil
	id.failureScope = grpcstatus.Error(codes.Unavailable, "SECRET_SCOPE")
	query(detail, 503)
	id.failureScope = nil
	profile.Permissions = []string{"device_scope.read"}
	query(detail, 403)
	query(list, 403)
	if d.get != nil || d.list != nil || strings.Contains(logs.String(), "SECRET_") {
		t.Fatal("范围不可用或仅有授权管理权限时仍查询设备，或日志未脱敏")
	}
}
