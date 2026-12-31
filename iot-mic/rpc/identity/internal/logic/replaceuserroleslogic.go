package logic

import (
	"context"
	"database/sql"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

// ReplaceUserRolesLogic 全量替换用户直接角色，保留组授权。
type ReplaceUserRolesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewReplaceUserRolesLogic 绑定当前请求上下文与身份服务依赖。
func NewReplaceUserRolesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReplaceUserRolesLogic {
	return &ReplaceUserRolesLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 全量替换用户直接角色，保留组授权。
func (l *ReplaceUserRolesLogic) ReplaceUserRoles(in *pb.RoleAdminReplaceRequest) (*pb.RoleAdminResult, error) {
	if err := validateRoleSet(in.Roles); err != nil {
		return nil, err
	}
	change := &pb.AdminChange{}
	// 在同一事务内核对可授予范围并记录实际增删的角色编号。
	err := adminWrite(l.ctx, l.svcCtx, in.ActorId, "role.assign", in.Client, func(tx *sql.Tx) error {
		return replaceRoleBindings(l.ctx, tx, in, false, change)
	})
	if err != nil {
		return nil, err
	}
	return &pb.RoleAdminResult{Id: in.Id, Change: change}, nil
}
