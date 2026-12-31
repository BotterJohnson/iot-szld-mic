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

// DeleteRoleLogic 删除无关联的角色。
type DeleteRoleLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 删除无关联的角色
func NewDeleteRoleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteRoleLogic {
	return &DeleteRoleLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// DeleteRole 转换角色契约参数并调用身份服务。
func (l *DeleteRoleLogic) DeleteRole(actorID int64, req *types.RoleAdminTargetRequest) (types.RoleAdminResult, error) {
	id, err := request.ParseID(req.Id)
	if err != nil {
		return types.RoleAdminResult{}, err
	}
	middleware.MarkDispatch(l.ctx, "identity")
	reply, err := l.svcCtx.Identity.DeleteRole(l.ctx, &identity.RoleAdminTargetRequest{ActorId: actorID, Client: req.Client, Id: id})
	return roleResult(l.ctx, reply, err)
}
