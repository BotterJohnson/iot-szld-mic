package logic

import (
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestGrantAdminRejectScope 检查含糊或重复的授权范围不会进入事务。
func TestGrantAdminRejectScope(t *testing.T) {
	l := NewReplaceRoleDeviceScopeLogic(t.Context(), nil)
	for _, in := range []*pb.GrantAdminReplaceScopeRequest{
		{Client: "web", DeviceScope: "selected"},
		{Client: "web", DeviceScope: "unknown", Devices: &pb.GrantAdminDeviceSet{}},
		{Client: "web", DeviceScope: "none", Devices: &pb.GrantAdminDeviceSet{DeviceIds: []int64{0}}},
		{Client: "mini", DeviceScope: "all", Devices: &pb.GrantAdminDeviceSet{DeviceIds: []int64{-1}}},
		{Client: "web", DeviceScope: "selected", Devices: &pb.GrantAdminDeviceSet{DeviceIds: []int64{-1, 0, -1}}},
	} {
		if _, err := l.ReplaceRoleDeviceScope(in); status.Code(err) != codes.InvalidArgument {
			t.Errorf("未拒绝错误设备范围 %v", err)
		}
	}
}

// TestGrantAdminRejectFields 拒绝未显式提供的规则、旧编码、越权写及重复规则。
func TestGrantAdminRejectFields(t *testing.T) {
	l := NewReplaceRoleFieldsLogic(t.Context(), nil)
	for _, rules := range []*pb.GrantAdminFieldSet{
		nil,
		{Fields: []*pb.GrantAdminField{nil}},
		{Fields: []*pb.GrantAdminField{{Code: "macno", AccessLevel: "read"}}},
		{Fields: []*pb.GrantAdminField{{Code: "sn", AccessLevel: "write"}}},
		{Fields: []*pb.GrantAdminField{{Code: "name", AccessLevel: "hidden"}}},
		{Fields: []*pb.GrantAdminField{{Code: "name", AccessLevel: "read"}, {Code: "name", AccessLevel: "write"}}},
	} {
		if _, err := l.ReplaceRoleFields(&pb.GrantAdminReplaceFieldsRequest{Client: "mini", Rules: rules}); status.Code(err) != codes.InvalidArgument {
			t.Errorf("未拒绝错误字段规则 %v", err)
		}
	}
}
