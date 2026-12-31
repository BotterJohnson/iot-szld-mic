package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

// ListUserRolesLogic 查询用户的直接角色和各组授权来源。
type ListUserRolesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewListUserRolesLogic 绑定当前请求上下文与身份服务依赖。
func NewListUserRolesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListUserRolesLogic {
	return &ListUserRolesLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 查询用户的直接角色和各组授权来源。
func (l *ListUserRolesLogic) ListUserRoles(in *pb.RoleAdminTargetRequest) (*pb.RoleAdminBindings, error) {
	if err := adminRead(l.ctx, l.svcCtx, in.ActorId, "role.read", in.Client); err != nil {
		return nil, err
	}
	result, err := roleBindings(l.ctx, l.svcCtx.DB, in.Client, in.Id, false)
	return result, adminError(err)
}
