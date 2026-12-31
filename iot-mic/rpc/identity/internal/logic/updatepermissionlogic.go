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

// UpdatePermissionLogic 仅编辑动作名称。
type UpdatePermissionLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewUpdatePermissionLogic 绑定本次请求及身份服务依赖。
func NewUpdatePermissionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdatePermissionLogic {
	return &UpdatePermissionLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// UpdatePermission 编辑动作名称。
func (l *UpdatePermissionLogic) UpdatePermission(in *pb.MenuAdminUpdatePermissionRequest) (*pb.MenuAdminWriteReply, error) {
	if in.GetId() <= 0 || !validPermissionName(in.Name) {
		return nil, status.Error(codes.InvalidArgument, "动作名称参数无效")
	}
	var change *pb.AdminChange
	// 变更和差异计算共用授权事务，避免状态在检查后发生变化。
	err := adminWrite(l.ctx, l.svcCtx, in.ActorId, "permission.update", in.Client, func(tx *sql.Tx) error {
		var err error
		change, err = renamePermission(l.ctx, tx, in)
		return err
	})
	if err != nil {
		return nil, err
	}
	return &pb.MenuAdminWriteReply{Id: in.Id, Change: change}, nil
}

// renamePermission 保留资源、动作、编码和既有角色引用，摘要不包含用户填写的名称。
func renamePermission(ctx context.Context, tx *sql.Tx, in *pb.MenuAdminUpdatePermissionRequest) (*pb.AdminChange, error) {
	if err := checkGrantPermission(ctx, tx, in.ActorId, in.Client, in.Id); err != nil {
		return nil, err
	}
	var before string
	if err := tx.QueryRowContext(ctx, `SELECT name FROM identity.sys_permission WHERE client=$1 AND id=$2 FOR UPDATE`, in.Client, in.Id).Scan(&before); err != nil {
		return nil, err
	}
	if before == in.Name {
		return &pb.AdminChange{Summary: "无变更"}, nil
	}
	_, err := tx.ExecContext(ctx, `UPDATE identity.sys_permission SET name=$3,updated_at=now(),updated_by=$4 WHERE client=$1 AND id=$2`, in.Client, in.Id, in.Name, in.ActorId)
	if err != nil {
		return nil, err
	}
	return &pb.AdminChange{ChangedFields: []string{"name"}, Summary: "修改动作名称"}, nil
}
