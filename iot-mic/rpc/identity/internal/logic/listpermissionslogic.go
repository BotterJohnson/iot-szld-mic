package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

// ListPermissionsLogic 按入口查询完整动作字典。
type ListPermissionsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewListPermissionsLogic 绑定本次请求及身份服务依赖。
func NewListPermissionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListPermissionsLogic {
	return &ListPermissionsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ListPermissions 查询动作字典。
func (l *ListPermissionsLogic) ListPermissions(in *pb.MenuAdminListRequest) (*pb.MenuAdminPermissionsReply, error) {
	if err := adminRead(l.ctx, l.svcCtx, in.GetActorId(), "permission.read", in.GetClient()); err != nil {
		return nil, err
	}
	items, err := listPermissionItems(l.ctx, l.svcCtx.DB, in.Client)
	if err != nil {
		return nil, adminError(err)
	}
	return &pb.MenuAdminPermissionsReply{Items: items}, nil
}

// listPermissionItems 按编码稳定排序，包含待启用的动作。
func listPermissionItems(ctx context.Context, q adminQuery, client string) ([]*pb.MenuAdminPermission, error) {
	rows, err := q.QueryContext(ctx, `SELECT id,client,resource,action,code,name,enabled FROM identity.sys_permission WHERE client=$1 ORDER BY code`, client)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]*pb.MenuAdminPermission, 0)
	for rows.Next() {
		item := new(pb.MenuAdminPermission)
		if err := rows.Scan(&item.Id, &item.Client, &item.Resource, &item.Action, &item.Code, &item.Name, &item.Enabled); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
