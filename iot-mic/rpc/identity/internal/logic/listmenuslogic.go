package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"github.com/zeromicro/go-zero/core/logx"
)

// ListMenusLogic 负责查询菜单树节点。
type ListMenusLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewListMenusLogic 为本次查询菜单树节点绑定请求上下文。
func NewListMenusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListMenusLogic {
	return &ListMenusLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

// ListMenus 查询菜单树节点，按操作者当前权限校验目标入口。
func (l *ListMenusLogic) ListMenus(in *pb.MenuAdminListRequest) (*pb.MenuAdminMenusReply, error) {
	if err := adminRead(l.ctx, l.svcCtx, in.ActorId, "menu.read", in.Client); err != nil {
		return nil, err
	}
	rows, err := l.svcCtx.DB.QueryContext(l.ctx, `SELECT client,id,parent_id,code,title,kind,coalesce(route,''),coalesce(icon,''),sort_order,enabled
 FROM identity.sys_menu WHERE client=$1 ORDER BY parent_id NULLS FIRST,sort_order,id`, in.Client)
	if err != nil {
		return nil, adminError(err)
	}
	defer rows.Close()
	out := &pb.MenuAdminMenusReply{}
	for rows.Next() {
		m := &pb.MenuAdminMenu{}
		if err := rows.Scan(&m.Client, &m.Id, &m.ParentId, &m.Code, &m.Title, &m.Kind, &m.Route, &m.Icon, &m.SortOrder, &m.Enabled); err != nil {
			return nil, adminError(err)
		}
		out.Items = append(out.Items, m)
	}
	if err := rows.Err(); err != nil {
		return nil, adminError(err)
	}
	return out, nil
}
