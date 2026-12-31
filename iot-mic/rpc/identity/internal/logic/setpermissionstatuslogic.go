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

// SetPermissionStatusLogic 核对旧授权后启停动作。
type SetPermissionStatusLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewSetPermissionStatusLogic 绑定本次请求及身份服务依赖。
func NewSetPermissionStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetPermissionStatusLogic {
	return &SetPermissionStatusLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// SetPermissionStatus 启停动作。
func (l *SetPermissionStatusLogic) SetPermissionStatus(in *pb.MenuAdminStatusRequest) (*pb.MenuAdminWriteReply, error) {
	if in.GetId() <= 0 || in.Enabled == nil {
		return nil, status.Error(codes.InvalidArgument, "动作状态参数无效")
	}
	var change *pb.AdminChange
	// 变更和差异计算共用授权事务，避免状态在检查后发生变化。
	err := adminWrite(l.ctx, l.svcCtx, in.ActorId, "permission.status", in.Client, func(tx *sql.Tx) error {
		var err error
		change, err = changePermissionStatus(l.ctx, tx, in.ActorId, in.Client, in.Id, *in.Enabled)
		return err
	})
	if err != nil {
		return nil, err
	}
	return &pb.MenuAdminWriteReply{Id: in.Id, Change: change}, nil
}

// changePermissionStatus 启停前检查已绑定角色，禁止恢复超出本人上限的授权。
func changePermissionStatus(ctx context.Context, tx *sql.Tx, actor int64, client string, id int64, enabled bool) (*pb.AdminChange, error) {
	if err := checkGrantPermission(ctx, tx, actor, client, id); err != nil {
		return nil, err
	}
	var before bool
	if err := tx.QueryRowContext(ctx, `SELECT enabled FROM identity.sys_permission WHERE client=$1 AND id=$2 FOR UPDATE`, client, id).Scan(&before); err != nil {
		return nil, err
	}
	if before == enabled {
		return &pb.AdminChange{Summary: "无变更"}, nil
	}
	_, err := tx.ExecContext(ctx, `UPDATE identity.sys_permission SET enabled=$3,updated_at=now(),updated_by=$4 WHERE client=$1 AND id=$2`, client, id, enabled, actor)
	if err != nil {
		return nil, err
	}
	summary := "停用动作"
	if enabled {
		summary = "启用动作"
	}
	return &pb.AdminChange{ChangedFields: []string{"enabled"}, Summary: summary}, nil
}
