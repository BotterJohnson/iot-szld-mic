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

// GetRoleFieldsLogic 读取角色字段规则。
type GetRoleFieldsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 读取角色字段授权
func NewGetRoleFieldsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetRoleFieldsLogic {
	return &GetRoleFieldsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// GetRoleFields 读取角色字段规则，操作者由本次认证结果提供。
func (l *GetRoleFieldsLogic) GetRoleFields(actorID int64, req *types.GrantAdminRoleRequest) (out types.GrantAdminFieldsData, err error) {
	roleID, err := grantRole(req.Client, req.Id)
	if err != nil {
		return out, err
	}

	middleware.MarkDispatch(l.ctx, "identity")
	reply, err := l.svcCtx.Identity.GetRoleFields(l.ctx, &identity.GrantAdminRoleRequest{ActorId: actorID, Client: req.Client, RoleId: roleID})
	if err != nil {
		return out, err
	}
	if reply == nil {
		return out, status.ErrUnavailable
	}

	return fieldsData(reply), nil
}
