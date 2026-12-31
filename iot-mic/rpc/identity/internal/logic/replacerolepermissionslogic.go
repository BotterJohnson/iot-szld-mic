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

// ReplaceRolePermissionsLogic 负责替换角色动作。
type ReplaceRolePermissionsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewReplaceRolePermissionsLogic 为本次替换角色动作绑定请求上下文。
func NewReplaceRolePermissionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReplaceRolePermissionsLogic {
	return &ReplaceRolePermissionsLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

// ReplaceRolePermissions 替换角色动作，按操作者当前权限校验目标入口。
func (l *ReplaceRolePermissionsLogic) ReplaceRolePermissions(in *pb.MenuAdminPermissionIdsRequest) (*pb.MenuAdminPermissionIdsReply, error) {
	if in.Targets == nil {
		return nil, status.Error(codes.InvalidArgument, "缺少授权集合")
	}
	ids := slices.Clone(in.Targets.PermissionIds)
	slices.Sort(ids)
	out := &pb.MenuAdminPermissionIdsReply{PermissionIds: ids}
	// 在同一事务完成授权复核、替换角色动作与变更记录。
	err := adminWrite(l.ctx, l.svcCtx, in.ActorId, "permission.grant", in.Client, func(tx *sql.Tx) error {
		var err error
		out.Change, err = roleActions.replace(l.ctx, tx, in.ActorId, in.Client, in.Id, ids)
		return err
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
