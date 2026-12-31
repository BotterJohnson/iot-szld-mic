package useradmin

import (
	"context"
	"strconv"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/zeromicro/go-zero/core/logx"
)

// ApproveUserLogic 审批并启用已获角色的 Web 账号。
type ApproveUserLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewApproveUserLogic 绑定当前请求和身份服务客户端。
func NewApproveUserLogic(ctx context.Context, s *svc.ServiceContext) *ApproveUserLogic {
	return &ApproveUserLogic{ctx: ctx, svcCtx: s, Logger: logx.WithContext(ctx)}
}

// ApproveUser 审批并启用已获角色的 Web 账号，只传递契约中声明的业务字段。
func (l *ApproveUserLogic) ApproveUser(actorID int64, req *types.UserAdminApproveRequest) (types.UserAdminWriteData, error) {
	var out types.UserAdminWriteData
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	middleware.MarkDispatch(l.ctx, "identity")
	reply, err := l.svcCtx.Identity.ApproveUser(l.ctx, &identity.UserAdminApproveRequest{ActorId: actorID, Client: req.Client, Id: id})
	if err != nil {
		return out, err
	}
	if reply == nil || reply.Id != id {
		return out, status.ErrUnavailable
	}
	middleware.MarkAdminChange(l.ctx, reply.GetChange())
	out.Id = strconv.FormatInt(reply.Id, 10)
	return out, nil
}
