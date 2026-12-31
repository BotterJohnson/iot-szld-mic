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

// ReplaceMenuPermissionsLogic 负责替换页面所需动作的请求和响应转换。
type ReplaceMenuPermissionsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewReplaceMenuPermissionsLogic 绑定请求上下文和身份服务。
func NewReplaceMenuPermissionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReplaceMenuPermissionsLogic {
	return &ReplaceMenuPermissionsLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// ReplaceMenuPermissions 以会话操作者身份替换页面所需动作，仅返回契约允许的字段。
func (l *ReplaceMenuPermissionsLogic) ReplaceMenuPermissions(actorID int64, req *types.MenuAdminPermissionIdsRequest) (types.MenuAdminPermissionIdsData, error) {
	id, err := request.ParseID(req.Id)
	if err != nil {
		return types.MenuAdminPermissionIdsData{}, err
	}
	ids, err := parseTargets(req.PermissionIds)
	if err != nil {
		return types.MenuAdminPermissionIdsData{}, err
	}
	middleware.MarkDispatch(l.ctx, "identity")
	reply, err := l.svcCtx.Identity.ReplaceMenuPermissions(l.ctx, &identity.MenuAdminPermissionIdsRequest{ActorId: actorID, Client: req.Client, Id: id, Targets: &identity.MenuAdminPermissionIdsReply{PermissionIds: ids}})
	if err != nil {
		return types.MenuAdminPermissionIdsData{}, err
	}
	middleware.MarkAdminChange(l.ctx, reply.GetChange())
	return types.MenuAdminPermissionIdsData{PermissionIds: targetStrings(reply.PermissionIds)}, nil
}
