package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

// GetRoleDeviceScopeLogic 读取角色设备范围。
type GetRoleDeviceScopeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewGetRoleDeviceScopeLogic 绑定当前请求及身份服务依赖。
func NewGetRoleDeviceScopeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetRoleDeviceScopeLogic {
	return &GetRoleDeviceScopeLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// GetRoleDeviceScope 读取目标端角色的设备范围和选中清单。
func (l *GetRoleDeviceScopeLogic) GetRoleDeviceScope(in *pb.GrantAdminRoleRequest) (*pb.GrantAdminDeviceScopeReply, error) {
	if err := adminRead(l.ctx, l.svcCtx, in.GetActorId(), "device_scope.read", in.GetClient()); err != nil {
		return nil, err
	}
	out, err := readGrantScope(l.ctx, l.svcCtx.DB, in.Client, in.RoleId)
	return out, adminError(err)
}
