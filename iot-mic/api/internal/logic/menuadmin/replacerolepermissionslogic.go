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

// ReplaceRolePermissionsLogic 负责替换角色动作的请求和响应转换。
type ReplaceRolePermissionsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewReplaceRolePermissionsLogic 绑定请求上下文和身份服务。
func NewReplaceRolePermissionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReplaceRolePermissionsLogic {
	return &ReplaceRolePermissionsLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// ReplaceRolePermissions 以会话操作者身份替换角色动作，仅返回契约允许的字段。
func (l *ReplaceRolePermissionsLogic) ReplaceRolePermissions(actorID int64, req *types.MenuAdminPermissionIdsRequest) (types.MenuAdminPermissionIdsData, error) {
	id, err := request.ParseID(req.Id)
	if err != nil {
		return types.MenuAdminPermissionIdsData{}, err
	}
	ids, err := parseTargets(req.PermissionIds)
	if err != nil {
		return types.MenuAdminPermissionIdsData{}, err
	}
	middleware.MarkDispatch(l.ctx, "identity")
	reply, err := l.svcCtx.Identity.ReplaceRolePermissions(l.ctx, &identity.MenuAdminPermissionIdsRequest{ActorId: actorID, Client: req.Client, Id: id, Targets: &identity.MenuAdminPermissionIdsReply{PermissionIds: ids}})
	if err != nil {
		return types.MenuAdminPermissionIdsData{}, err
	}
	middleware.MarkAdminChange(l.ctx, reply.GetChange())
	return types.MenuAdminPermissionIdsData{PermissionIds: targetStrings(reply.PermissionIds)}, nil
}
