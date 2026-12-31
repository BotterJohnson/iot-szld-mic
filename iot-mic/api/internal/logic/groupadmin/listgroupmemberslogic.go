// Code scaffolded by goctl. Safe to edit.

package groupadmin

import (
	"context"
	"strconv"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
)

// ListGroupMembersLogic 查询用户组直属成员。
type ListGroupMembersLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewListGroupMembersLogic 绑定请求上下文和服务依赖。
func NewListGroupMembersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListGroupMembersLogic {
	return &ListGroupMembersLogic{ctx: ctx, svcCtx: svcCtx}
}

// ListGroupMembers 查询用户组直属成员。
func (l *ListGroupMembersLogic) ListGroupMembers(actorID int64, req *types.GroupAdminListGroupMembersRequest) (types.GroupAdminMembers, error) {
	var out types.GroupAdminMembers
	if req.Client != "web" && req.Client != "mini" {
		return out, status.ErrBadRequest
	}
	in := &identity.GroupAdminListGroupMembersRequest{ActorId: actorID, Client: req.Client}
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	in.Id = id

	middleware.MarkDispatch(l.ctx, "identity")
	reply, err := l.svcCtx.Identity.ListGroupMembers(l.ctx, in)
	if err != nil {
		return out, err
	}
	out.UserIds = make([]string, 0, len(reply.UserIds))
	for _, id := range reply.UserIds {
		out.UserIds = append(out.UserIds, strconv.FormatInt(id, 10))
	}
	return out, nil
}
