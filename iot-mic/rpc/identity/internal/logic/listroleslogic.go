package logic

import (
	"context"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

// ListRolesLogic 按入口分页查询角色。
type ListRolesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewListRolesLogic 绑定当前请求上下文与身份服务依赖。
func NewListRolesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListRolesLogic {
	return &ListRolesLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 按入口分页查询角色。
func (l *ListRolesLogic) ListRoles(in *pb.RoleAdminListRequest) (*pb.RoleAdminList, error) {
	if in.Page < 1 || in.PageSize < 1 || in.PageSize > 100 {
		return nil, status.Error(codes.InvalidArgument, "无效分页")
	}
	if err := adminRead(l.ctx, l.svcCtx, in.ActorId, "role.read", in.Client); err != nil {
		return nil, err
	}
	res := &pb.RoleAdminList{}
	if err := l.svcCtx.DB.QueryRowContext(l.ctx, `SELECT count(*) FROM identity.sys_role WHERE client=$1`, in.Client).Scan(&res.Total); err != nil {
		return nil, adminError(err)
	}
	rows, err := l.svcCtx.DB.QueryContext(l.ctx, `SELECT id,client,code,name,description,enabled,device_scope
    FROM identity.sys_role WHERE client=$1 ORDER BY id DESC LIMIT $2 OFFSET $3`,
		in.Client, in.PageSize, int64(in.Page-1)*int64(in.PageSize))
	if err != nil {
		return nil, adminError(err)
	}
	defer rows.Close()
	for rows.Next() {
		item := &pb.RoleAdminItem{}
		if err := rows.Scan(&item.Id, &item.Client, &item.Code, &item.Name, &item.Description, &item.Enabled, &item.DeviceScope); err != nil {
			return nil, adminError(err)
		}
		res.Items = append(res.Items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, adminError(err)
	}
	return res, nil
}
