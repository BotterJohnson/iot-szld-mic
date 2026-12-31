// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package roleadmin

import (
	"context"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

// ListUserRolesLogic 查询用户的直接角色和各组授权来源。
type ListUserRolesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 查询用户的直接角色和各组授权来源
func NewListUserRolesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListUserRolesLogic {
	return &ListUserRolesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// ListUserRoles 转换角色契约参数并调用身份服务。
func (l *ListUserRolesLogic) ListUserRoles(actorID int64, req *types.RoleAdminTargetRequest) (types.RoleAdminBindings, error) {
	id, err := request.ParseID(req.Id)
	if err != nil {
		return types.RoleAdminBindings{}, err
	}
	middleware.MarkDispatch(l.ctx, "identity")
	reply, err := l.svcCtx.Identity.ListUserRoles(l.ctx, &identity.RoleAdminTargetRequest{ActorId: actorID, Client: req.Client, Id: id})
	return roleBindings(reply, err)
}
