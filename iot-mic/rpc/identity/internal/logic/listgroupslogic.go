// Code scaffolded by goctl. Safe to edit.

package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
)

// ListGroupsLogic 查询用户组树及直属人数。
type ListGroupsLogic struct {
	organizationRead
}

// NewListGroupsLogic 绑定请求上下文和服务依赖。
func NewListGroupsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListGroupsLogic {
	return &ListGroupsLogic{organizationRead: newOrganizationRead(ctx, svcCtx)}
}

// ListGroups 查询用户组树及直属人数。
func (l *ListGroupsLogic) ListGroups(in *pb.GroupAdminListGroupsRequest) (*pb.GroupAdminList, error) {
	if err := l.authorize(in.ActorId, in.Client); err != nil {
		return nil, err
	}
	items, err := l.reader.Groups(l.ctx, in.Client)
	if err != nil {
		return nil, adminError(err)
	}
	return &pb.GroupAdminList{Items: items}, nil
}
