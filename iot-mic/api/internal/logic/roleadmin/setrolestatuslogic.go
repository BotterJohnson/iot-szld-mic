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

// SetRoleStatusLogic 启停角色。
type SetRoleStatusLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 启停角色
func NewSetRoleStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetRoleStatusLogic {
	return &SetRoleStatusLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// SetRoleStatus 转换角色契约参数并调用身份服务。
func (l *SetRoleStatusLogic) SetRoleStatus(actorID int64, req *types.RoleAdminStatusRequest) (types.RoleAdminResult, error) {
	id, err := request.ParseID(req.Id)
	if err != nil {
		return types.RoleAdminResult{}, err
	}
	middleware.MarkDispatch(l.ctx, "identity")
	reply, err := l.svcCtx.Identity.SetRoleStatus(l.ctx, &identity.RoleAdminStatusRequest{ActorId: actorID, Client: req.Client, Id: id, Enabled: req.Enabled})
	return roleResult(l.ctx, reply, err)
}
