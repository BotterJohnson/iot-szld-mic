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

// UpdateGroupLogic 修改用户组和父级。
type UpdateGroupLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewUpdateGroupLogic 绑定请求上下文和服务依赖。
func NewUpdateGroupLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateGroupLogic {
	return &UpdateGroupLogic{ctx: ctx, svcCtx: svcCtx}
}

// UpdateGroup 修改用户组和父级。
func (l *UpdateGroupLogic) UpdateGroup(actorID int64, req *types.GroupAdminUpdateGroupRequest) (types.GroupAdminResult, error) {
	var out types.GroupAdminResult
	if req.Client != "web" && req.Client != "mini" || req.ParentId == nil {
		return out, status.ErrBadRequest
	}
	in := &identity.GroupAdminUpdateGroupRequest{ActorId: actorID, Client: req.Client, Name: req.Name, Code: req.Code}
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	in.Id = id
	if *req.ParentId != "" {
		parent, err := request.ParseID(*req.ParentId)
		if err != nil {
			return out, err
		}
		in.ParentId = &parent
	}

	middleware.MarkDispatch(l.ctx, "identity")
	reply, err := l.svcCtx.Identity.UpdateGroup(l.ctx, in)
	if err != nil {
		return out, err
	}
	middleware.MarkAdminChange(l.ctx, reply.GetChange())
	out.Id = strconv.FormatInt(reply.Id, 10)
	return out, nil
}
