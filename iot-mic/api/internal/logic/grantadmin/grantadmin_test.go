package grantadmin

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"google.golang.org/grpc"
)

// grantTestDevice 仅模拟设备服务的目标核验契约，返回不可授予的业务结果。
type grantTestDevice struct {
	device.Device
	checked *device.ValidateGrantTargetsRequest
}

// ValidateGrantTargets 记录实际送审目标，便于核对有符号编号和字段读写分类。
func (d *grantTestDevice) ValidateGrantTargets(_ context.Context, in *device.ValidateGrantTargetsRequest, _ ...grpc.CallOption) (*device.ValidateGrantTargetsResponse, error) {
	d.checked = in
	return &device.ValidateGrantTargetsResponse{Valid: false}, nil
}

// TestGrantAdminGateway 校验目标不合法时，身份服务不应收到写请求。
func TestGrantAdminGateway(t *testing.T) {
	d := &grantTestDevice{}
	s := &svc.ServiceContext{Device: d}
	scope := NewReplaceRoleDeviceScopeLogic(t.Context(), s)
	req := &types.GrantAdminReplaceScopeRequest{Id: "-1", Client: "web", DeviceScope: "selected"}
	if _, err := scope.ReplaceRoleDeviceScope(1, req); !errors.Is(err, status.ErrBadRequest) || d.checked != nil {
		t.Error("漏传设备清单不能等同清空")
	}
	req.DeviceIds = []string{"-2", "0", "3"}
	if _, err := scope.ReplaceRoleDeviceScope(1, req); !errors.Is(err, status.ErrBadRequest) || !slices.Equal(d.checked.GetDeviceIds(), []int64{-2, 0, 3}) {
		t.Error("无效设备目标未被整批拒绝")
	}
	fields := NewReplaceRoleFieldsLogic(t.Context(), s)
	input := &types.GrantAdminReplaceFieldsRequest{Id: "0", Client: "web"}
	d.checked = nil
	if _, err := fields.ReplaceRoleFields(1, input); !errors.Is(err, status.ErrBadRequest) || d.checked != nil {
		t.Error("漏传字段规则不能等同清空")
	}
	input.Fields = []types.GrantAdminField{{Code: "sn", AccessLevel: "write"}, {Code: "name", AccessLevel: "read"}}
	if _, err := fields.ReplaceRoleFields(1, input); !errors.Is(err, status.ErrBadRequest) || !slices.Equal(d.checked.GetFieldCodes(), []string{"sn", "name"}) || !slices.Equal(d.checked.GetWriteFields(), []string{"sn"}) {
		t.Error("设备服务未核验完整读写字段")
	}
}

// grantTestIdentity 仅应收到明确传入的空集。
type grantTestIdentity struct{ identity.Identity }

// ReplaceRoleDeviceScope 确认空集与未传在 RPC 边界仍可区分。
func (s grantTestIdentity) ReplaceRoleDeviceScope(_ context.Context, in *identity.GrantAdminReplaceScopeRequest, _ ...grpc.CallOption) (*identity.GrantAdminDeviceScopeReply, error) {
	if in.Devices == nil || len(in.Devices.DeviceIds) != 0 || in.ActorId != 1 || in.RoleId != -1 {
		return nil, status.ErrBadRequest
	}
	return &identity.GrantAdminDeviceScopeReply{DeviceScope: "selected"}, nil
}

// TestGrantAdminClear 允许显式空集，清空无需核验不存在的目标。
func TestGrantAdminClear(t *testing.T) {
	l := NewReplaceRoleDeviceScopeLogic(t.Context(), &svc.ServiceContext{Identity: grantTestIdentity{}})
	out, err := l.ReplaceRoleDeviceScope(1, &types.GrantAdminReplaceScopeRequest{Client: "web", Id: "-1", DeviceScope: "selected", DeviceIds: []string{}})
	if err != nil || out.DeviceScope != "selected" || out.DeviceIds == nil || len(out.DeviceIds) != 0 {
		t.Fatal("显式清空丢失或响应应为空数组")
	}
}
