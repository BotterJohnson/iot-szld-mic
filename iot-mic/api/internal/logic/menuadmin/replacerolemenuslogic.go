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

// ReplaceRoleMenusLogic 负责替换角色菜单的请求和响应转换。
type ReplaceRoleMenusLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewReplaceRoleMenusLogic 绑定请求上下文和身份服务。
func NewReplaceRoleMenusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReplaceRoleMenusLogic {
	return &ReplaceRoleMenusLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// ReplaceRoleMenus 以会话操作者身份替换角色菜单，仅返回契约允许的字段。
func (l *ReplaceRoleMenusLogic) ReplaceRoleMenus(actorID int64, req *types.MenuAdminMenuIdsRequest) (types.MenuAdminMenuIdsData, error) {
	id, err := request.ParseID(req.Id)
	if err != nil {
		return types.MenuAdminMenuIdsData{}, err
	}
	ids, err := parseTargets(req.MenuIds)
	if err != nil {
		return types.MenuAdminMenuIdsData{}, err
	}
	middleware.MarkDispatch(l.ctx, "identity")
	reply, err := l.svcCtx.Identity.ReplaceRoleMenus(l.ctx, &identity.MenuAdminMenuIdsRequest{ActorId: actorID, Client: req.Client, Id: id, Targets: &identity.MenuAdminMenuIdsReply{MenuIds: ids}})
	if err != nil {
		return types.MenuAdminMenuIdsData{}, err
	}
	middleware.MarkAdminChange(l.ctx, reply.GetChange())
	return types.MenuAdminMenuIdsData{MenuIds: targetStrings(reply.MenuIds)}, nil
}
