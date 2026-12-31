package logic

import (
	"context"
	"database/sql"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"slices"
)

// ReplaceRoleMenusLogic 负责替换角色菜单。
type ReplaceRoleMenusLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewReplaceRoleMenusLogic 为本次替换角色菜单绑定请求上下文。
func NewReplaceRoleMenusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReplaceRoleMenusLogic {
	return &ReplaceRoleMenusLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

// ReplaceRoleMenus 替换角色菜单，按操作者当前权限校验目标入口。
func (l *ReplaceRoleMenusLogic) ReplaceRoleMenus(in *pb.MenuAdminMenuIdsRequest) (*pb.MenuAdminMenuIdsReply, error) {
	if in.Targets == nil {
		return nil, status.Error(codes.InvalidArgument, "缺少授权集合")
	}
	ids := slices.Clone(in.Targets.MenuIds)
	slices.Sort(ids)
	out := &pb.MenuAdminMenuIdsReply{MenuIds: ids}
	// 在同一事务完成授权复核、替换角色菜单与变更记录。
	err := adminWrite(l.ctx, l.svcCtx, in.ActorId, "menu.grant", in.Client, func(tx *sql.Tx) error {
		var err error
		out.Change, err = roleEntries.replace(l.ctx, tx, in.ActorId, in.Client, in.Id, ids)
		return err
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
