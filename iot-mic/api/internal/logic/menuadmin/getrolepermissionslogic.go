// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package menuadmin

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/zeromicro/go-zero/core/logx"
)

// GetRolePermissionsLogic 负责查询角色动作的请求和响应转换。
type GetRolePermissionsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewGetRolePermissionsLogic 绑定请求上下文和身份服务。
func NewGetRolePermissionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetRolePermissionsLogic {
	return &GetRolePermissionsLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// GetRolePermissions 以会话操作者身份查询角色动作，仅返回契约允许的字段。
func (l *GetRolePermissionsLogic) GetRolePermissions(actorID int64, req *types.MenuAdminGetRequest) (types.MenuAdminPermissionIdsData, error) {
	id, err := request.ParseID(req.Id)
	if err != nil {
		return types.MenuAdminPermissionIdsData{}, err
	}
	middleware.MarkDispatch(l.ctx, "identity")
	reply, err := l.svcCtx.Identity.GetRolePermissions(l.ctx, &identity.MenuAdminGetRequest{ActorId: actorID, Client: req.Client, Id: id})
	if err != nil {
		return types.MenuAdminPermissionIdsData{}, err
	}
	return types.MenuAdminPermissionIdsData{PermissionIds: targetStrings(reply.PermissionIds)}, nil
}
