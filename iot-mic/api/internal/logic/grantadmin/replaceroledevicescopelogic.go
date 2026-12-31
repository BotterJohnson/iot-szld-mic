// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package grantadmin

import (
	"context"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

// ReplaceRoleDeviceScopeLogic 替换角色设备范围。
type ReplaceRoleDeviceScopeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 替换角色设备范围
func NewReplaceRoleDeviceScopeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReplaceRoleDeviceScopeLogic {
	return &ReplaceRoleDeviceScopeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// ReplaceRoleDeviceScope 替换角色设备范围，操作者由本次认证结果提供。
func (l *ReplaceRoleDeviceScopeLogic) ReplaceRoleDeviceScope(actorID int64, req *types.GrantAdminReplaceScopeRequest) (out types.GrantAdminDeviceScopeData, err error) {
	roleID, err := grantRole(req.Client, req.Id)
	if err != nil {
		return out, err
	}
	if req.DeviceIds == nil || req.DeviceScope != "selected" && ((req.DeviceScope != "none" && req.DeviceScope != "all") || len(req.DeviceIds) > 0) {
		return out, status.ErrBadRequest
	}
	ids := make([]int64, len(req.DeviceIds))
	seen := make(map[int64]bool, len(ids))
	for i, raw := range req.DeviceIds {
		id, err := request.ParseID(raw)
		if err != nil || seen[id] {
			return out, status.ErrBadRequest
		}
		seen[id] = true
		ids[i] = id
	}
	if err := validateTargets(l.ctx, l.svcCtx.Device, &device.ValidateGrantTargetsRequest{DeviceIds: ids}); err != nil {
		return out, err
	}
	middleware.MarkDispatch(l.ctx, "identity")
	reply, err := l.svcCtx.Identity.ReplaceRoleDeviceScope(l.ctx, &identity.GrantAdminReplaceScopeRequest{ActorId: actorID, Client: req.Client, RoleId: roleID, DeviceScope: req.DeviceScope, Devices: &identity.GrantAdminDeviceSet{DeviceIds: ids}})
	if err != nil {
		return out, err
	}
	if reply == nil {
		return out, status.ErrUnavailable
	}
	middleware.MarkAdminChange(l.ctx, reply.GetChange())
	return scopeData(reply), nil
}
