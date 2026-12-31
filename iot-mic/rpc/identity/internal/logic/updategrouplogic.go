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

// UpdateGroupLogic 修改用户组和父级。
type UpdateGroupLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewUpdateGroupLogic 绑定请求上下文和服务依赖。
func NewUpdateGroupLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateGroupLogic {
	return &UpdateGroupLogic{ctx: ctx, svcCtx: svcCtx}
}

// UpdateGroup 修改用户组和父级。
func (l *UpdateGroupLogic) UpdateGroup(in *pb.GroupAdminUpdateGroupRequest) (*pb.GroupAdminResult, error) {
	if !groupTextValid(in.Code, 64) || !groupTextValid(in.Name, 100) {
		return nil, status.Error(codes.InvalidArgument, "组参数错误")
	}
	id := in.Id
	change := &pb.AdminChange{Summary: "修改用户组和父级"}
	// 权限校验和组变更在同一管理事务内完成。
	err := adminWrite(l.ctx, l.svcCtx, in.ActorId, "group.update", in.Client, func(tx *sql.Tx) error {
		if err := checkGrantGroup(l.ctx, tx, in.ActorId, in.Client, id); err != nil {
			return err
		}
		if err := validateGroupParent(l.ctx, tx, in.Client, id, in.ParentId); err != nil {
			return err
		}
		var parentChanged, codeChanged, nameChanged bool
		if err := tx.QueryRowContext(l.ctx, `SELECT parent_id IS DISTINCT FROM $3::bigint,code<>$4,name<>$5 FROM identity.sys_group WHERE client=$1 AND id=$2 FOR UPDATE`, in.Client, id, in.ParentId, in.Code, in.Name).Scan(&parentChanged, &codeChanged, &nameChanged); err != nil {
			return err
		}
		if parentChanged {
			change.ChangedFields = append(change.ChangedFields, "parentId")
		}
		if codeChanged {
			change.ChangedFields = append(change.ChangedFields, "code")
		}
		if nameChanged {
			change.ChangedFields = append(change.ChangedFields, "name")
		}
		if len(change.ChangedFields) == 0 {
			return nil
		}
		return tx.QueryRowContext(l.ctx, `UPDATE identity.sys_group SET parent_id=$3,code=$4,name=$5,updated_by=$6,updated_at=now()
 WHERE client=$1 AND id=$2 RETURNING id`, in.Client, id, in.ParentId, in.Code, in.Name, in.ActorId).Scan(&id)
	})
	if err != nil {
		return nil, err
	}
	return &pb.GroupAdminResult{Id: id, Change: change}, nil
}
