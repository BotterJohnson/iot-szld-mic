package operationadmin

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
	"google.golang.org/grpc"
)

// scopedIdentity 提供两个角色，分别只可查看各自设备的不同字段。
type scopedIdentity struct {
	identity.Identity
	permissions []string
}

// Authenticate 为测试提供固定的管理员和本次有效的权限。
func (s scopedIdentity) Authenticate(_ context.Context, req *identity.AuthenticateRequest, _ ...grpc.CallOption) (*identity.Profile, error) {
	if req.Action != "mini.operations" {
		return nil, status.ErrForbidden
	}
	return &identity.Profile{UserId: 7, Permissions: s.permissions}, nil
}

// GetGrantScope 只对已核验的测试操作者返回设备和字段上限。
func (scopedIdentity) GetGrantScope(_ context.Context, req *identity.GetGrantScopeRequest, _ ...grpc.CallOption) (*identity.GetGrantScopeReply, error) {
	if req.ActorId != 7 {
		return nil, status.ErrForbidden
	}
	return &identity.GetGrantScopeReply{Scopes: []*identity.GrantScope{
		{DeviceIds: []int64{-10}, ReadableFields: []string{"name"}},
		{DeviceIds: []int64{0}, ReadableFields: []string{"is_wifi_config"}},
	}}, nil
}

// scopedOperations 模拟平台按网关传入的设备范围查询。
type scopedOperations struct{ platform.Platform }

// ListMiniOperations 验证零值条件与设备上限，返回含多余字段的记录。
func (scopedOperations) ListMiniOperations(_ context.Context, req *platform.ListMiniOperationsRequest, _ ...grpc.CallOption) (*platform.ListMiniOperationsReply, error) {
	if req.Page != 1 || req.PageSize != 20 || req.UserId == nil || *req.UserId != 0 || req.DeviceId != nil || req.AllDevices || len(req.AllowedDeviceIds) != 2 {
		return nil, status.ErrForbidden
	}
	return &platform.ListMiniOperationsReply{Total: 2, Items: []*platform.MiniOperation{
		{Id: 9007199254740993, DeviceId: -10, ChangedFields: []string{"name", "is_wifi_config"}},
		{DeviceId: 0, ChangedFields: []string{"name", "is_wifi_config"}},
	}}, nil
}

// TestOperationDeviceFields 按每台设备独立过滤可见字段，拒绝跨角色拼接。
func TestOperationDeviceFields(t *testing.T) {
	principal := &scopedIdentity{permissions: []string{"mini.operations", "mini.manage", "device_scope.read"}}
	sc := &svc.ServiceContext{Identity: principal, Platform: scopedOperations{}}
	handler := ListMiniOperationsHandler(sc)
	// 通过管理端公共鉴权和查询参数解析进入业务处理器。
	run := func(query string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "/api/v1/identity/mini/operations?"+query, nil)
		r.Header.Set("Authorization", "Bearer test-access")
		rec := httptest.NewRecorder()
		handler(rec, r)
		return rec
	}
	rec := run("userId=0")
	var response types.OperationAdminResponse
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &response) != nil {
		t.Fatal("授权查询响应无效")
	}
	reply := response.Data
	if len(reply.Items) != 2 || reply.Total != 2 {
		t.Fatal("授权查询未返回两条结果")
	}
	if reply.Items[0].Id != "9007199254740993" || reply.Items[0].DeviceId != "-10" || reply.Items[1].DeviceId != "0" {
		t.Fatal("有符号编号或精度丢失")
	}
	for i, field := range []string{"name", "is_wifi_config"} {
		if fields := reply.Items[i].ChangedFields; len(fields) != 1 || fields[0] != field {
			t.Fatal("超出设备可读范围")
		}
	}
	for _, query := range []string{"", "userId=0&deviceId=", "userId=+1", "deviceId=22"} {
		if run(query).Code == 200 {
			t.Error("未拒绝无效或越权查询")
		}
	}
	for _, permissions := range [][]string{{"mini.operations", "device_scope.read"}, {"mini.operations", "mini.manage"}} {
		principal.permissions = permissions
		if run("userId=0").Code == 200 {
			t.Error("缺少附加权限仍可读取操作")
		}
	}
}
