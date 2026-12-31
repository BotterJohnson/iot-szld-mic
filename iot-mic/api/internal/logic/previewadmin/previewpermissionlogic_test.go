package previewadmin_test

import (
	"context"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/previewadmin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"google.golang.org/grpc"
)

// previewDevice 只接收本次预览指定的设备及写入字段。
type previewDevice struct {
	device.Device
	valid   bool
	request *device.ValidateGrantTargetsRequest
}

// ValidateGrantTargets 核对非正数设备编号和写入字段完整保留。
func (d *previewDevice) ValidateGrantTargets(_ context.Context, in *device.ValidateGrantTargetsRequest, _ ...grpc.CallOption) (*device.ValidateGrantTargetsResponse, error) {
	d.request = in
	return &device.ValidateGrantTargetsResponse{Valid: d.valid}, nil
}

// previewIdentity 保存预览请求用于核实受信任操作者和目标用户未被混淆。
type previewIdentity struct {
	identity.Identity
	request *identity.PreviewPermissionRequest
}

// PreviewPermission 返回包含零值组编号和负数角色编号的授权来源。
func (s *previewIdentity) PreviewPermission(_ context.Context, in *identity.PreviewPermissionRequest, _ ...grpc.CallOption) (*identity.PreviewPermissionReply, error) {
	s.request = in
	group := int64(0)
	name := "合成组"
	return &identity.PreviewPermissionReply{Allowed: true, ReasonCode: "allowed", Roles: []*identity.PreviewRole{
		{RoleId: -9, Sources: []*identity.PreviewRoleSource{{Kind: "direct"}, {Kind: "group", GroupId: &group, GroupName: &name}}},
	}}, nil
}

// TestPreviewDevice 设备核验失败必须停止分派，编号零和负数应在两端正确往返。
func TestPreviewDevice(t *testing.T) {
	d, ids := &previewDevice{}, &previewIdentity{}
	logic := previewadmin.NewPreviewPermissionLogic(t.Context(), &svc.ServiceContext{Identity: ids, Device: d})
	zero := "0"
	req := &types.PreviewPermissionRequest{Client: "web", UserId: "-3", Action: "device.update", DeviceId: &zero, WriteFields: []string{"name"}}
	if _, err := logic.PreviewPermission(-1, req); err == nil || ids.request != nil {
		t.Fatal("设备核验失败时不应转发")
	}
	d.valid = true
	out, err := logic.PreviewPermission(-1, req)
	if len(d.request.DeviceIds) != 1 || d.request.DeviceIds[0] != 0 || len(d.request.WriteFields) != 1 || d.request.WriteFields[0] != "name" {
		t.Fatal("设备字段或编号未传递")
	}
	if err != nil || ids.request == nil || ids.request.ActorId != -1 || ids.request.UserId != -3 || ids.request.DeviceId == nil || *ids.request.DeviceId != 0 {
		t.Fatal("预览主体或设备编号错误")
	}
	if !out.Allowed || len(out.Roles) != 1 || out.Roles[0].RoleId != "-9" || len(out.Roles[0].Sources) != 2 ||
		out.Roles[0].Sources[0].GroupId != nil || out.Roles[0].Sources[1].GroupId == nil || *out.Roles[0].Sources[1].GroupId != "0" {
		t.Fatal("角色或授权来源编号丢失")
	}
}

// TestPreviewDeviceActions 预览建档时校验字段，预览现有设备动作时校验目标。
func TestPreviewDeviceActions(t *testing.T) {
	d, ids := &previewDevice{valid: true}, &previewIdentity{}
	l := previewadmin.NewPreviewPermissionLogic(t.Context(), &svc.ServiceContext{Identity: ids, Device: d})
	req := &types.PreviewPermissionRequest{Client: "web", UserId: "9", WriteFields: []string{"sn", "device_no"}}
	for _, action := range []string{"device.create", "device.import"} {
		req.Action = action
		if _, err := l.PreviewPermission(1, req); err != nil || d.request == nil || len(d.request.DeviceIds) != 0 || len(d.request.WriteFields) != 2 {
			t.Fatal("建档预览应校验完整字段", action)
		}
	}
	id := "-1"
	req.DeviceId = &id
	req.WriteFields = []string{}
	for _, action := range []string{"device.activate", "device_fault.report", "ota.configure", "location.read", "device_command.send"} {
		req.Action = action
		if _, err := l.PreviewPermission(1, req); err != nil || len(d.request.DeviceIds) != 1 || d.request.DeviceIds[0] != -1 {
			t.Fatal("操作预览缺少设备校验", action)
		}
	}
}
