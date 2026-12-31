package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"github.com/zeromicro/go-zero/core/logx"
)

// GetMenuPermissionsLogic 负责查询页面所需动作。
type GetMenuPermissionsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewGetMenuPermissionsLogic 为本次查询页面所需动作绑定请求上下文。
func NewGetMenuPermissionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetMenuPermissionsLogic {
	return &GetMenuPermissionsLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

// GetMenuPermissions 查询页面所需动作，按操作者当前权限校验目标入口。
func (l *GetMenuPermissionsLogic) GetMenuPermissions(in *pb.MenuAdminGetRequest) (*pb.MenuAdminPermissionIdsReply, error) {
	if err := adminRead(l.ctx, l.svcCtx, in.ActorId, "menu.read", in.Client); err != nil {
		return nil, err
	}
	ids, err := menuRequirements.read(l.ctx, l.svcCtx.DB, in.Client, in.Id)
	if err != nil {
		return nil, adminError(err)
	}
	return &pb.MenuAdminPermissionIdsReply{PermissionIds: ids}, nil
}
