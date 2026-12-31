package logic

import (
	"context"
	"database/sql"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

// ReplaceGroupRolesLogic 全量替换组角色，保留用户直授。
type ReplaceGroupRolesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewReplaceGroupRolesLogic 绑定当前请求上下文与身份服务依赖。
func NewReplaceGroupRolesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReplaceGroupRolesLogic {
	return &ReplaceGroupRolesLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 全量替换组角色，保留用户直授。
func (l *ReplaceGroupRolesLogic) ReplaceGroupRoles(in *pb.RoleAdminReplaceRequest) (*pb.RoleAdminResult, error) {
	if err := validateRoleSet(in.Roles); err != nil {
		return nil, err
	}
	change := &pb.AdminChange{}
	// 在同一事务内核对可授予范围并记录实际增删的角色编号。
	err := adminWrite(l.ctx, l.svcCtx, in.ActorId, "role.assign", in.Client, func(tx *sql.Tx) error {
		return replaceRoleBindings(l.ctx, tx, in, true, change)
	})
	if err != nil {
		return nil, err
	}
	return &pb.RoleAdminResult{Id: in.Id, Change: change}, nil
}
