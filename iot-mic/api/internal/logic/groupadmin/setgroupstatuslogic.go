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

// SetGroupStatusLogic 启停用户组。
type SetGroupStatusLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewSetGroupStatusLogic 绑定请求上下文和服务依赖。
func NewSetGroupStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetGroupStatusLogic {
	return &SetGroupStatusLogic{ctx: ctx, svcCtx: svcCtx}
}

// SetGroupStatus 启停用户组。
func (l *SetGroupStatusLogic) SetGroupStatus(actorID int64, req *types.GroupAdminSetGroupStatusRequest) (types.GroupAdminResult, error) {
	var out types.GroupAdminResult
	if req.Client != "web" && req.Client != "mini" || req.Enabled == nil {
		return out, status.ErrBadRequest
	}
	in := &identity.GroupAdminSetGroupStatusRequest{ActorId: actorID, Client: req.Client, Enabled: req.Enabled}
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	in.Id = id

	middleware.MarkDispatch(l.ctx, "identity")
	reply, err := l.svcCtx.Identity.SetGroupStatus(l.ctx, in)
	if err != nil {
		return out, err
	}
	middleware.MarkAdminChange(l.ctx, reply.GetChange())
	out.Id = strconv.FormatInt(reply.Id, 10)
	return out, nil
}
