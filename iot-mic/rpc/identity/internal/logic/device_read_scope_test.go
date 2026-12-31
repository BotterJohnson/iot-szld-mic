package logic

import (
	"slices"
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/adminpolicy"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestDeviceReadAction 只允许显式授予的设备查询动作，不改变完整管理员的判定。
func TestDeviceReadAction(t *testing.T) {
	p := &pb.Profile{Roles: []string{"reader"}, Permissions: []string{"device.read", "device.update"}}
	if !allowed(p, "device.read") || !allowed(p, "device.update") || allowed(p, "device.unregistered") {
		t.Fatal("设备动作白名单不符合已接入范围")
	}
	p.Permissions = adminpolicy.Actions()
	if allowed(p, "device.read") {
		t.Fatal("管理权限不能代替设备查询授权")
	}
}

// TestDeviceReadScope 设备查询不继承管理范围，同一角色必须同时拥有查询动作和对应设备。
func TestDeviceReadScope(t *testing.T) {
	admin := &roleAuthority{permissions: map[string]bool{}, scope: "all", fields: map[string]string{"sn": "read"}}
	for _, action := range adminpolicy.Actions() {
		admin.permissions[action] = true
	}
	reader := &roleAuthority{permissions: map[string]bool{"device.read": true}, scope: "selected"}
	grants := grantSet{1: admin, 2: reader}
	for _, scope := range []string{"none", "selected"} {
		reader.scope = scope
		out, err := grants.deviceReadScope()
		if err != nil || len(out.GetScopes()) != 0 {
			t.Fatal("无设备授权时应返回空范围")
		}
	}
	reader.devices = map[int64]bool{0: true, -8: true}
	reader.fields = map[string]string{"name": "write", "version": "read", "firmware_version": "read", "sn": "hidden", "unknown": "read"}
	grants[3] = &roleAuthority{permissions: map[string]bool{"device.read": true}, scope: "all", fields: map[string]string{"last_heartbeat_at": "read"}}
	out, err := grants.deviceReadScope()
	if err != nil || len(out.GetScopes()) != 2 {
		t.Fatal("应保留两个查询角色的独立范围")
	}
	selected, all := out.Scopes[0], out.Scopes[1]
	if selected.All || !slices.Equal(selected.DeviceIds, []int64{-8, 0}) ||
		!slices.Equal(selected.ReadableFields, []string{"firmware_version", "name"}) ||
		!all.All || len(all.DeviceIds) != 0 || !slices.Equal(all.ReadableFields, []string{"last_heartbeat_at"}) {
		t.Fatal("角色设备或可读字段被错误合并")
	}
	delete(reader.permissions, "device.read")
	delete(grants, 3)
	if out, err := grants.deviceReadScope(); out != nil || status.Code(err) != codes.PermissionDenied {
		t.Fatal("撤销查询动作后必须拒绝完整管理员读取设备")
	}
}

// TestDeviceReadScopeUnavailable 未传请求及存储故障分别拒绝，错误信息不带操作者编号。
func TestDeviceReadScopeUnavailable(t *testing.T) {
	l := NewGetDeviceReadScopeLogic(t.Context(), &svc.ServiceContext{})
	if out, err := l.GetDeviceReadScope(nil); out != nil || status.Code(err) != codes.InvalidArgument {
		t.Fatal("缺少请求不能按零值账号查询")
	}
	out, err := l.GetDeviceReadScope(&pb.GetDeviceReadScopeRequest{ActorId: -874001})
	if out != nil || status.Code(err) != codes.Unavailable || strings.Contains(err.Error(), "874001") {
		t.Fatal("权限库不可用时必须拒绝且不返回账号编号")
	}
}
