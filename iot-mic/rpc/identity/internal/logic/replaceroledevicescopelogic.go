package logic

import (
	"context"
	"database/sql"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

// ReplaceRoleDeviceScopeLogic 替换角色设备范围。
type ReplaceRoleDeviceScopeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewReplaceRoleDeviceScopeLogic 绑定当前请求及身份服务依赖。
func NewReplaceRoleDeviceScopeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReplaceRoleDeviceScopeLogic {
	return &ReplaceRoleDeviceScopeLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ReplaceRoleDeviceScope 在授权上限内整体替换角色设备范围。
func (l *ReplaceRoleDeviceScopeLogic) ReplaceRoleDeviceScope(in *pb.GrantAdminReplaceScopeRequest) (*pb.GrantAdminDeviceScopeReply, error) {
	if err := validateGrantScope(in); err != nil {
		return nil, err
	}
	var out *pb.GrantAdminDeviceScopeReply
	// 同一事务内校验原有和替换后的角色，任何一步失败都撤销整次操作。
	err := adminWrite(l.ctx, l.svcCtx, in.ActorId, "device_scope.update", in.Client, func(tx *sql.Tx) error {
		if in.DeviceScope == "all" {
			if err := requireAdminAction(l.ctx, tx, in.ActorId, "device_scope.all", in.Client); err != nil {
				return err
			}
		}
		if err := checkGrantRole(l.ctx, tx, in.ActorId, in.Client, in.RoleId); err != nil {
			return err
		}
		before, err := readGrantScope(l.ctx, tx, in.Client, in.RoleId)
		if err != nil {
			return err
		}
		if err := saveGrantScope(l.ctx, tx, in); err != nil {
			return err
		}
		if err := checkGrantRole(l.ctx, tx, in.ActorId, in.Client, in.RoleId); err != nil {
			return err
		}
		out, err = readGrantScope(l.ctx, tx, in.Client, in.RoleId)
		if err != nil {
			return err
		}
		out.Change = grantScopeDelta(before, out)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
