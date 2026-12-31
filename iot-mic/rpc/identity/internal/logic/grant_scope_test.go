package logic

import (
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/adminpolicy"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"slices"
	"testing"
)

// TestManagementActions 管理动作独立于页面，可用动作必须在白名单和当前授权中同时存在。
func TestManagementActions(t *testing.T) {
	p := &pb.Profile{Roles: []string{"manager"}, Permissions: append(adminpolicy.Actions(), "arbitrary.create")}
	for _, a := range adminpolicy.Actions() {
		if !allowed(p, a) {
			t.Fatalf("管理动作未生效 %s", a)
		}
	}
	if allowed(p, "arbitrary.create") {
		t.Fatal("未接入动作被错误放行")
	}
}

// TestGetGrantScope 授权过滤保留同角色的设备范围与字段，缺少权限存储时直接拒绝。
func TestGetGrantScope(t *testing.T) {
	if _, err := NewGetGrantScopeLogic(t.Context(), &svc.ServiceContext{}).GetGrantScope(&pb.GetGrantScopeRequest{ActorId: 1}); status.Code(err) != codes.Unavailable {
		t.Fatal("无权限库仍可获取范围")
	}
	roles := grantSet{
		1: &roleAuthority{permissions: map[string]bool{"device_scope.read": true}, scope: "selected", devices: map[int64]bool{0: true}, fields: map[string]string{"name": "write"}},
		2: &roleAuthority{permissions: map[string]bool{"device.read": true}, scope: "all", fields: map[string]string{"sn": "read"}},
	}
	result := roles.scopes()
	if len(result) != 1 || !slices.Equal(result[0].DeviceIds, []int64{0}) || !slices.Equal(result[0].ReadableFields, []string{"name"}) {
		t.Fatal("跨角色拼接了设备或字段")
	}
}
