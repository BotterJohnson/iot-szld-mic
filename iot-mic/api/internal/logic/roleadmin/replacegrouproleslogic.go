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

// ReplaceGroupRolesLogic 全量替换组角色，保留用户直授。
type ReplaceGroupRolesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 全量替换组角色，保留用户直授
func NewReplaceGroupRolesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReplaceGroupRolesLogic {
	return &ReplaceGroupRolesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// ReplaceGroupRoles 转换角色契约参数并调用身份服务。
func (l *ReplaceGroupRolesLogic) ReplaceGroupRoles(actorID int64, req *types.RoleAdminReplaceRequest) (types.RoleAdminResult, error) {
	id, err := request.ParseID(req.Id)
	if err != nil {
		return types.RoleAdminResult{}, err
	}
	roles, err := roleSet(req.RoleIds)
	if err != nil {
		return types.RoleAdminResult{}, err
	}
	middleware.MarkDispatch(l.ctx, "identity")
	reply, err := l.svcCtx.Identity.ReplaceGroupRoles(l.ctx, &identity.RoleAdminReplaceRequest{ActorId: actorID, Client: req.Client, Id: id, Roles: roles})
	return roleResult(l.ctx, reply, err)
}
