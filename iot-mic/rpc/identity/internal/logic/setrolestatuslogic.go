package logic

import (
	"context"
	"database/sql"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

// SetRoleStatusLogic 启停角色。
type SetRoleStatusLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewSetRoleStatusLogic 绑定当前请求上下文与身份服务依赖。
func NewSetRoleStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetRoleStatusLogic {
	return &SetRoleStatusLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 启停角色。
func (l *SetRoleStatusLogic) SetRoleStatus(in *pb.RoleAdminStatusRequest) (*pb.RoleAdminResult, error) {
	if in.Enabled == nil {
		return nil, status.Error(codes.InvalidArgument, "缺少角色状态")
	}
	change := &pb.AdminChange{Summary: "角色状态未变化"}
	// 即使当前角色停用也要检查完整授权，防止通过启用获得更高权限。
	err := adminWrite(l.ctx, l.svcCtx, in.ActorId, "role.status", in.Client, func(tx *sql.Tx) error {
		if err := checkGrantRole(l.ctx, tx, in.ActorId, in.Client, in.Id); err != nil {
			return err
		}
		var previous bool
		if err := tx.QueryRowContext(l.ctx, `SELECT enabled FROM identity.sys_role WHERE client=$1 AND id=$2 FOR UPDATE`, in.Client, in.Id).Scan(&previous); err != nil {
			return err
		}
		if previous == in.GetEnabled() {
			return nil
		}
		change.ChangedFields = []string{"enabled"}
		change.Summary = "角色从启用改为停用"
		if in.GetEnabled() {
			change.Summary = "角色从停用改为启用"
		}
		_, err := tx.ExecContext(l.ctx, `UPDATE identity.sys_role SET enabled=$3,updated_by=$4,updated_at=now()
        WHERE client=$1 AND id=$2`, in.Client, in.Id, in.GetEnabled(), in.ActorId)
		return err
	})
	if err != nil {
		return nil, err
	}
	return &pb.RoleAdminResult{Id: in.Id, Change: change}, nil
}
