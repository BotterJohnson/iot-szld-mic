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

// CreateGroupLogic 创建用户组。
type CreateGroupLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewCreateGroupLogic 绑定请求上下文和服务依赖。
func NewCreateGroupLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateGroupLogic {
	return &CreateGroupLogic{ctx: ctx, svcCtx: svcCtx}
}

// CreateGroup 创建用户组。
func (l *CreateGroupLogic) CreateGroup(actorID int64, req *types.GroupAdminCreateGroupRequest) (types.GroupAdminResult, error) {
	var out types.GroupAdminResult
	if req.Client != "web" && req.Client != "mini" || req.ParentId == nil || req.Enabled == nil {
		return out, status.ErrBadRequest
	}
	in := &identity.GroupAdminCreateGroupRequest{ActorId: actorID, Client: req.Client, Name: req.Name, Code: req.Code, Enabled: req.Enabled}

	if *req.ParentId != "" {
		parent, err := request.ParseID(*req.ParentId)
		if err != nil {
			return out, err
		}
		in.ParentId = &parent
	}

	middleware.MarkDispatch(l.ctx, "identity")
	reply, err := l.svcCtx.Identity.CreateGroup(l.ctx, in)
	if err != nil {
		return out, err
	}
	middleware.MarkAdminChange(l.ctx, reply.GetChange())
	out.Id = strconv.FormatInt(reply.Id, 10)
	return out, nil
}
