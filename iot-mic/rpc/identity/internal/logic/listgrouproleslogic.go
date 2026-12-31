package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

// ListGroupRolesLogic 查询组的直接角色。
type ListGroupRolesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewListGroupRolesLogic 绑定当前请求上下文与身份服务依赖。
func NewListGroupRolesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListGroupRolesLogic {
	return &ListGroupRolesLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 查询组的直接角色。
func (l *ListGroupRolesLogic) ListGroupRoles(in *pb.RoleAdminTargetRequest) (*pb.RoleAdminBindings, error) {
	if err := adminRead(l.ctx, l.svcCtx, in.ActorId, "role.read", in.Client); err != nil {
		return nil, err
	}
	result, err := roleBindings(l.ctx, l.svcCtx.DB, in.Client, in.Id, true)
	return result, adminError(err)
}
