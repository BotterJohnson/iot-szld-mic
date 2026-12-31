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

// CreateGroupLogic 创建用户组。
type CreateGroupLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewCreateGroupLogic 绑定请求上下文和服务依赖。
func NewCreateGroupLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateGroupLogic {
	return &CreateGroupLogic{ctx: ctx, svcCtx: svcCtx}
}

// CreateGroup 创建用户组。
func (l *CreateGroupLogic) CreateGroup(in *pb.GroupAdminCreateGroupRequest) (*pb.GroupAdminResult, error) {
	if !groupTextValid(in.Code, 64) || !groupTextValid(in.Name, 100) || in.Enabled == nil {
		return nil, status.Error(codes.InvalidArgument, "组参数错误")
	}
	id := newID()
	change := &pb.AdminChange{Summary: "创建用户组"}
	// 权限校验和组变更在同一管理事务内完成。
	err := adminWrite(l.ctx, l.svcCtx, in.ActorId, "group.create", in.Client, func(tx *sql.Tx) error {

		if err := validateGroupParent(l.ctx, tx, in.Client, id, in.ParentId); err != nil {
			return err
		}
		change.ChangedFields = []string{"code", "name", "parentId", "enabled"}
		if *in.Enabled {
			change.Summary = "创建启用的用户组"
		} else {
			change.Summary = "创建停用的用户组"
		}
		_, err := tx.ExecContext(l.ctx, `INSERT INTO identity.sys_group(id,client,parent_id,code,name,enabled,created_by,updated_by)
VALUES ($1,$2,$3,$4,$5,$6,$7,$7)`, id, in.Client, in.ParentId, in.Code, in.Name, *in.Enabled, in.ActorId)
		return err
	})
	if err != nil {
		return nil, err
	}
	return &pb.GroupAdminResult{Id: id, Change: change}, nil
}
