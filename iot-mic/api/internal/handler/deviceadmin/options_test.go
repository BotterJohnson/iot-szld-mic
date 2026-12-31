package deviceadmin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/zeromicro/go-zero/rest/httpx"
	"google.golang.org/grpc"
)

// optionIdentity 模拟身份服务按本次会话返回的角色范围。
type optionIdentity struct {
	identity.Identity
	permissions []string
}

// Authenticate 提供已核验的固定操作者和当前权限。
func (i *optionIdentity) Authenticate(context.Context, *identity.AuthenticateRequest, ...grpc.CallOption) (*identity.Profile, error) {
	return &identity.Profile{UserId: 9, Permissions: i.permissions}, nil
}

// GetGrantScope 只对指定操作者返回一台允许查看序列号的设备。
func (i *optionIdentity) GetGrantScope(_ context.Context, req *identity.GetGrantScopeRequest, _ ...grpc.CallOption) (*identity.GetGrantScopeReply, error) {
	if req.ActorId != 9 {
		return nil, status.ErrForbidden
	}
	return &identity.GetGrantScopeReply{Scopes: []*identity.GrantScope{{DeviceIds: []int64{-8}, ReadableFields: []string{"sn"}}}}, nil
}

// optionDevice 模拟按身份范围查询的设备服务，返回只有序列号的候选项。
type optionDevice struct {
	device.Device
}

// SearchGrantDevices 只接受已授权范围及默认分页，保留关键词前导零。
func (d optionDevice) SearchGrantDevices(_ context.Context, req *device.SearchGrantDevicesRequest, _ ...grpc.CallOption) (*device.SearchGrantDevicesResponse, error) {
	if req.Page != 1 || req.PageSize != 20 || req.Keyword != "001" || len(req.Scopes) != 1 {
		return nil, status.ErrBadRequest
	}
	scope := req.Scopes[0]
	if scope.All || len(scope.DeviceIds) != 1 || scope.DeviceIds[0] != -8 || len(scope.ReadableFields) != 1 || scope.ReadableFields[0] != "sn" {
		return nil, status.ErrForbidden
	}
	return &device.SearchGrantDevicesResponse{Total: 1, Items: []*device.GrantDevice{{Id: -8, Sn: &req.Keyword}}}, nil
}

// ValidateGrantTargets 返回设备服务发布的字段说明。
func (d optionDevice) ValidateGrantTargets(context.Context, *device.ValidateGrantTargetsRequest, ...grpc.CallOption) (*device.ValidateGrantTargetsResponse, error) {
	return &device.ValidateGrantTargetsResponse{Valid: true, Fields: []*device.GrantField{{Code: "name", Name: "设备名称", Writable: true}}}, nil
}

// TestGrantOptions 检查两种动作独立鉴权，序列号和设备主键保持字符串，未授权字段缺省。
func TestGrantOptions(t *testing.T) {
	httpx.SetErrorHandlerCtx(status.Error)
	actor := &optionIdentity{permissions: []string{"device_scope.read"}}
	ctx := &svc.ServiceContext{Identity: actor, Device: optionDevice{}}
	// 请求经过实际 Handler，只替换跨服务边界。
	query := func(handler http.HandlerFunc, path string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, "/api/v1/identity/"+path, nil)
		r.Header.Set("Authorization", "Bearer example")
		w := httptest.NewRecorder()
		handler(w, r)
		return w
	}
	page := query(ListDeviceOptionsHandler(ctx), "device-options?keyword=001")
	if page.Code != 200 || !strings.Contains(page.Body.String(), `"id":"-8"`) ||
		!strings.Contains(page.Body.String(), `"sn":"001"`) || strings.Contains(page.Body.String(), `"name"`) ||
		strings.Contains(page.Body.String(), `"deviceNo"`) {
		t.Fatalf("设备范围或字段响应异常 %d %s", page.Code, page.Body)
	}
	if query(ListDeviceOptionsHandler(ctx), "device-options?all=true").Code != 400 {
		t.Fatal("不得通过查询参数自行扩大范围")
	}
	if query(ListFieldOptionsHandler(ctx), "field-options").Code != 403 {
		t.Fatal("设备范围查询权限不能用于字段目录")
	}
	actor.permissions = []string{"field_scope.read"}
	fields := query(ListFieldOptionsHandler(ctx), "field-options")
	if fields.Code != 200 || !strings.Contains(fields.Body.String(), `"writable":true`) {
		t.Fatalf("字段目录响应异常 %d %s", fields.Code, fields.Body)
	}
	if query(ListDeviceOptionsHandler(ctx), "device-options?keyword=001").Code != 403 {
		t.Fatal("字段目录权限不能用于设备范围查询")
	}
}
