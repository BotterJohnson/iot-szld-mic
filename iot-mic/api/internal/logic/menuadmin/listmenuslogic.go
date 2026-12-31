// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package menuadmin

import (
	"context"
	"strconv"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/zeromicro/go-zero/core/logx"
)

// ListMenusLogic 负责查询菜单树节点的请求和响应转换。
type ListMenusLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewListMenusLogic 绑定请求上下文和身份服务。
func NewListMenusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListMenusLogic {
	return &ListMenusLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// ListMenus 以会话操作者身份查询菜单树节点，仅返回契约允许的字段。
func (l *ListMenusLogic) ListMenus(actorID int64, req *types.MenuAdminListRequest) (types.MenuAdminMenusData, error) {
	middleware.MarkDispatch(l.ctx, "identity")
	reply, err := l.svcCtx.Identity.ListMenus(l.ctx, &identity.MenuAdminListRequest{ActorId: actorID, Client: req.Client})
	if err != nil {
		return types.MenuAdminMenusData{}, err
	}
	out := types.MenuAdminMenusData{Items: make([]types.MenuAdminMenu, 0, len(reply.Items))}
	for _, row := range reply.Items {
		item := types.MenuAdminMenu{Id: strconv.FormatInt(row.Id, 10), Client: row.Client, Code: row.Code, Enabled: row.Enabled, Title: row.Title, Kind: row.Kind, Route: row.Route, Icon: row.Icon, SortOrder: row.SortOrder}
		if row.ParentId != nil {
			parent := strconv.FormatInt(*row.ParentId, 10)
			item.ParentId = &parent
		}
		out.Items = append(out.Items, item)
	}
	return out, nil
}
