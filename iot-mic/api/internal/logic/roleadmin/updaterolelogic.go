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

// UpdateRoleLogic 修改角色编码、名称及说明。
type UpdateRoleLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 修改角色编码、名称及说明
func NewUpdateRoleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateRoleLogic {
	return &UpdateRoleLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// UpdateRole 转换角色契约参数并调用身份服务。
func (l *UpdateRoleLogic) UpdateRole(actorID int64, req *types.RoleAdminUpdateRequest) (types.RoleAdminResult, error) {
	id, err := request.ParseID(req.Id)
	if err != nil {
		return types.RoleAdminResult{}, err
	}
	middleware.MarkDispatch(l.ctx, "identity")
	reply, err := l.svcCtx.Identity.UpdateRole(l.ctx, &identity.RoleAdminUpdateRequest{ActorId: actorID, Client: req.Client, Id: id, Code: req.Code, Name: req.Name, Description: req.Description})
	return roleResult(l.ctx, reply, err)
}
