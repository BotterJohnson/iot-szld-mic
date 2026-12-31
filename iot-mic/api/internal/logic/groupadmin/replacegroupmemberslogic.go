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

// ReplaceGroupMembersLogic 全量替换用户组成员。
type ReplaceGroupMembersLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewReplaceGroupMembersLogic 绑定请求上下文和服务依赖。
func NewReplaceGroupMembersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReplaceGroupMembersLogic {
	return &ReplaceGroupMembersLogic{ctx: ctx, svcCtx: svcCtx}
}

// ReplaceGroupMembers 全量替换用户组成员。
func (l *ReplaceGroupMembersLogic) ReplaceGroupMembers(actorID int64, req *types.GroupAdminReplaceGroupMembersRequest) (types.GroupAdminResult, error) {
	var out types.GroupAdminResult
	if req.Client != "web" && req.Client != "mini" || req.UserIds == nil {
		return out, status.ErrBadRequest
	}
	in := &identity.GroupAdminReplaceGroupMembersRequest{ActorId: actorID, Client: req.Client}
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	in.Id = id
	// 即使列表为空也发送集合消息，让 RPC 区分显式清空和缺省。
	in.Members = &identity.GroupAdminMemberSet{}

	for _, raw := range req.UserIds {
		member, err := request.ParseID(raw)
		if err != nil {
			return out, err
		}
		in.Members.UserIds = append(in.Members.UserIds, member)
	}
	middleware.MarkDispatch(l.ctx, "identity")
	reply, err := l.svcCtx.Identity.ReplaceGroupMembers(l.ctx, in)
	if err != nil {
		return out, err
	}
	middleware.MarkAdminChange(l.ctx, reply.GetChange())
	out.Id = strconv.FormatInt(reply.Id, 10)
	return out, nil
}
