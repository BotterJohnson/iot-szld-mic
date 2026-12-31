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

// GetRoleMenusLogic 负责查询角色菜单的请求和响应转换。
type GetRoleMenusLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewGetRoleMenusLogic 绑定请求上下文和身份服务。
func NewGetRoleMenusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetRoleMenusLogic {
	return &GetRoleMenusLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// GetRoleMenus 以会话操作者身份查询角色菜单，仅返回契约允许的字段。
func (l *GetRoleMenusLogic) GetRoleMenus(actorID int64, req *types.MenuAdminGetRequest) (types.MenuAdminMenuIdsData, error) {
	id, err := request.ParseID(req.Id)
	if err != nil {
		return types.MenuAdminMenuIdsData{}, err
	}
	middleware.MarkDispatch(l.ctx, "identity")
	reply, err := l.svcCtx.Identity.GetRoleMenus(l.ctx, &identity.MenuAdminGetRequest{ActorId: actorID, Client: req.Client, Id: id})
	if err != nil {
		return types.MenuAdminMenuIdsData{}, err
	}
	return types.MenuAdminMenuIdsData{MenuIds: targetStrings(reply.MenuIds)}, nil
}
