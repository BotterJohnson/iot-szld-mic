package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"github.com/zeromicro/go-zero/core/logx"
)

// GetRoleMenusLogic 负责查询角色菜单。
type GetRoleMenusLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewGetRoleMenusLogic 为本次查询角色菜单绑定请求上下文。
func NewGetRoleMenusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetRoleMenusLogic {
	return &GetRoleMenusLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

// GetRoleMenus 查询角色菜单，按操作者当前权限校验目标入口。
func (l *GetRoleMenusLogic) GetRoleMenus(in *pb.MenuAdminGetRequest) (*pb.MenuAdminMenuIdsReply, error) {
	if err := adminRead(l.ctx, l.svcCtx, in.ActorId, "menu.read", in.Client); err != nil {
		return nil, err
	}
	ids, err := roleEntries.read(l.ctx, l.svcCtx.DB, in.Client, in.Id)
	if err != nil {
		return nil, adminError(err)
	}
	return &pb.MenuAdminMenuIdsReply{MenuIds: ids}, nil
}
