package grantadmin

import (
	"context"
	"strconv"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
)

// grantRole 只接受明确目标端，操作者始终使用已验证的后台身份。
func grantRole(client, id string) (int64, error) {
	if client != "web" && client != "mini" {
		return 0, status.ErrBadRequest
	}
	return request.ParseID(id)
}

// validateTargets 写入前由设备服务整批核验，清空时无需核验目标。
func validateTargets(ctx context.Context, d device.Device, targets *device.ValidateGrantTargetsRequest) error {
	if len(targets.DeviceIds) == 0 && len(targets.FieldCodes) == 0 {
		return nil
	}
	if d == nil {
		return status.ErrUnavailable
	}
	middleware.MarkDispatch(ctx, "device")
	check, err := d.ValidateGrantTargets(ctx, targets)
	if err != nil {
		return err
	}
	if check == nil {
		return status.ErrUnavailable
	}
	if !check.Valid {
		return status.ErrBadRequest
	}
	return nil
}

// scopeData 保留十进制精度，空选中清单固定返回空数组。
func scopeData(reply *identity.GrantAdminDeviceScopeReply) types.GrantAdminDeviceScopeData {
	out := types.GrantAdminDeviceScopeData{DeviceScope: reply.DeviceScope, DeviceIds: make([]string, len(reply.DeviceIds))}
	for i, id := range reply.DeviceIds {
		out.DeviceIds[i] = strconv.FormatInt(id, 10)
	}
	return out
}

// fieldsData 仅下发角色已有的字段规则，不将内部审计信息放入业务响应。
func fieldsData(reply *identity.GrantAdminFieldsReply) types.GrantAdminFieldsData {
	out := types.GrantAdminFieldsData{Fields: make([]types.GrantAdminField, len(reply.Fields))}
	for i, f := range reply.Fields {
		out.Fields[i] = types.GrantAdminField{Code: f.GetCode(), AccessLevel: f.GetAccessLevel()}
	}
	return out
}
