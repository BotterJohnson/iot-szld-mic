// Code scaffolded by goctl. Safe to edit.

package groupadmin

import (
	"context"
	"strconv"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
)

// ListGroupsLogic 查询用户组树及直属人数。
type ListGroupsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewListGroupsLogic 绑定请求上下文和服务依赖。
func NewListGroupsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListGroupsLogic {
	return &ListGroupsLogic{ctx: ctx, svcCtx: svcCtx}
}

// ListGroups 查询用户组树及直属人数。
func (l *ListGroupsLogic) ListGroups(actorID int64, req *types.GroupAdminListGroupsRequest) (types.GroupAdminList, error) {
	var out types.GroupAdminList
	if req.Client != "web" && req.Client != "mini" {
		return out, status.ErrBadRequest
	}
	in := &identity.GroupAdminListGroupsRequest{ActorId: actorID, Client: req.Client}

	middleware.MarkDispatch(l.ctx, "identity")
	reply, err := l.svcCtx.Identity.ListGroups(l.ctx, in)
	if err != nil {
		return out, err
	}
	out.Items = make([]types.GroupAdminItem, 0, len(reply.Items))
	for _, g := range reply.Items {
		item := types.GroupAdminItem{Id: strconv.FormatInt(g.Id, 10), Client: g.Client, Code: g.Code, Name: g.Name, Enabled: g.Enabled, MemberCount: g.MemberCount}
		if g.ParentId != nil {
			item.ParentId = strconv.FormatInt(*g.ParentId, 10)
		}
		out.Items = append(out.Items, item)
	}
	return out, nil
}
