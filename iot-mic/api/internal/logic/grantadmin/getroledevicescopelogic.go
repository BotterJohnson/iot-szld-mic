// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package grantadmin

import (
	"context"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

// GetRoleDeviceScopeLogic 读取角色设备范围。
type GetRoleDeviceScopeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 读取角色设备范围
func NewGetRoleDeviceScopeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetRoleDeviceScopeLogic {
	return &GetRoleDeviceScopeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// GetRoleDeviceScope 读取角色设备范围，操作者由本次认证结果提供。
func (l *GetRoleDeviceScopeLogic) GetRoleDeviceScope(actorID int64, req *types.GrantAdminRoleRequest) (out types.GrantAdminDeviceScopeData, err error) {
	roleID, err := grantRole(req.Client, req.Id)
	if err != nil {
		return out, err
	}

	middleware.MarkDispatch(l.ctx, "identity")
	reply, err := l.svcCtx.Identity.GetRoleDeviceScope(l.ctx, &identity.GrantAdminRoleRequest{ActorId: actorID, Client: req.Client, RoleId: roleID})
	if err != nil {
		return out, err
	}
	if reply == nil {
		return out, status.ErrUnavailable
	}

	return scopeData(reply), nil
}
