// Code scaffolded by goctl. Safe to edit.

package logic

import (
	"context"
	"database/sql"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// SetGroupStatusLogic 启停用户组。
type SetGroupStatusLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewSetGroupStatusLogic 绑定请求上下文和服务依赖。
func NewSetGroupStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetGroupStatusLogic {
	return &SetGroupStatusLogic{ctx: ctx, svcCtx: svcCtx}
}

// SetGroupStatus 启停用户组。
func (l *SetGroupStatusLogic) SetGroupStatus(in *pb.GroupAdminSetGroupStatusRequest) (*pb.GroupAdminResult, error) {
	if in.Enabled == nil {
		return nil, status.Error(codes.InvalidArgument, "组参数错误")
	}
	id := in.Id
	change := &pb.AdminChange{Summary: "启停用户组"}
	// 权限校验和组变更在同一管理事务内完成。
	err := adminWrite(l.ctx, l.svcCtx, in.ActorId, "group.status", in.Client, func(tx *sql.Tx) error {
		if err := checkGrantGroup(l.ctx, tx, in.ActorId, in.Client, id); err != nil {
			return err
		}
		var enabled bool
		if err := tx.QueryRowContext(l.ctx, `SELECT enabled FROM identity.sys_group WHERE client=$1 AND id=$2 FOR UPDATE`, in.Client, id).Scan(&enabled); err != nil {
			return err
		}
		if enabled == *in.Enabled {
			return nil
		}
		change.ChangedFields = []string{"enabled"}
		if *in.Enabled {
			change.Summary = "用户组由停用改为启用"
		} else {
			change.Summary = "用户组由启用改为停用"
		}
		return tx.QueryRowContext(l.ctx, `UPDATE identity.sys_group SET enabled=$3,updated_by=$4,updated_at=now()
 WHERE client=$1 AND id=$2 RETURNING id`, in.Client, id, *in.Enabled, in.ActorId).Scan(&id)
	})
	if err != nil {
		return nil, err
	}
	return &pb.GroupAdminResult{Id: id, Change: change}, nil
}
