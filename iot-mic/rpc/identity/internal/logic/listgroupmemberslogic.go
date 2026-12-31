// Code scaffolded by goctl. Safe to edit.

package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
)

// ListGroupMembersLogic 查询用户组直属成员。
type ListGroupMembersLogic struct {
	organizationRead
}

// NewListGroupMembersLogic 绑定请求上下文和服务依赖。
func NewListGroupMembersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListGroupMembersLogic {
	return &ListGroupMembersLogic{organizationRead: newOrganizationRead(ctx, svcCtx)}
}

// ListGroupMembers 查询用户组直属成员。
func (l *ListGroupMembersLogic) ListGroupMembers(in *pb.GroupAdminListGroupMembersRequest) (*pb.GroupAdminMembers, error) {
	if err := l.authorize(in.ActorId, in.Client); err != nil {
		return nil, err
	}
	ids, err := l.reader.DirectMembers(l.ctx, in.Client, in.Id)
	if err != nil {
		return nil, adminError(err)
	}
	return &pb.GroupAdminMembers{UserIds: ids}, nil
}
