package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

// GetRoleFieldsLogic 读取角色字段规则。
type GetRoleFieldsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewGetRoleFieldsLogic 绑定当前请求及身份服务依赖。
func NewGetRoleFieldsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetRoleFieldsLogic {
	return &GetRoleFieldsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// GetRoleFields 读取角色的显式字段规则，未配置的字段默认隐藏。
func (l *GetRoleFieldsLogic) GetRoleFields(in *pb.GrantAdminRoleRequest) (*pb.GrantAdminFieldsReply, error) {
	if err := adminRead(l.ctx, l.svcCtx, in.GetActorId(), "field_scope.read", in.GetClient()); err != nil {
		return nil, err
	}
	out, err := readGrantFields(l.ctx, l.svcCtx.DB, in.Client, in.RoleId)
	return out, adminError(err)
}
