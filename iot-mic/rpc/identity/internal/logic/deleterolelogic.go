package logic

import (
	"context"
	"database/sql"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

// DeleteRoleLogic 删除无关联的角色。
type DeleteRoleLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewDeleteRoleLogic 绑定当前请求上下文与身份服务依赖。
func NewDeleteRoleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteRoleLogic {
	return &DeleteRoleLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 删除无关联的角色。
func (l *DeleteRoleLogic) DeleteRole(in *pb.RoleAdminTargetRequest) (*pb.RoleAdminResult, error) {
	change := &pb.AdminChange{ChangedFields: []string{"role"}, Summary: "删除无关联角色"}
	// 六类关联均由 V2 的非级联外键保护，冲突时由管理事务统一回滚并返回冲突状态。
	err := adminWrite(l.ctx, l.svcCtx, in.ActorId, "role.delete", in.Client, func(tx *sql.Tx) error {
		if err := checkGrantRole(l.ctx, tx, in.ActorId, in.Client, in.Id); err != nil {
			return err
		}
		var deleted int64
		return tx.QueryRowContext(l.ctx, `DELETE FROM identity.sys_role WHERE client=$1 AND id=$2 RETURNING id`, in.Client, in.Id).Scan(&deleted)
	})
	if err != nil {
		return nil, err
	}
	return &pb.RoleAdminResult{Id: in.Id, Change: change}, nil
}
