// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package roleadmin

import (
	"context"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

// CreateRoleLogic 创建角色，设备范围默认为 none。
type CreateRoleLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 创建角色，设备范围默认为 none
func NewCreateRoleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateRoleLogic {
	return &CreateRoleLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// CreateRole 转换角色契约参数并调用身份服务。
func (l *CreateRoleLogic) CreateRole(actorID int64, req *types.RoleAdminCreateRequest) (types.RoleAdminResult, error) {
	middleware.MarkDispatch(l.ctx, "identity")
	reply, err := l.svcCtx.Identity.CreateRole(l.ctx, &identity.RoleAdminCreateRequest{ActorId: actorID, Client: req.Client, Code: req.Code, Name: req.Name, Description: req.Description, Enabled: req.Enabled})
	return roleResult(l.ctx, reply, err)
}
