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

// ResetUserPasswordLogic 重置 Web 账号密码。
type ResetUserPasswordLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewResetUserPasswordLogic 绑定当前请求和身份服务客户端。
func NewResetUserPasswordLogic(ctx context.Context, s *svc.ServiceContext) *ResetUserPasswordLogic {
	return &ResetUserPasswordLogic{ctx: ctx, svcCtx: s, Logger: logx.WithContext(ctx)}
}

// ResetUserPassword 重置 Web 账号密码，只传递契约中声明的业务字段。
func (l *ResetUserPasswordLogic) ResetUserPassword(actorID int64, req *types.UserAdminResetRequest) (types.UserAdminWriteData, error) {
	var out types.UserAdminWriteData
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	middleware.MarkDispatch(l.ctx, "identity")
	reply, err := l.svcCtx.Identity.ResetUserPassword(l.ctx, &identity.UserAdminResetRequest{
		ActorId: actorID, Client: req.Client, Id: id, NewPassword: req.NewPassword,
	}, svc.PasswordCallTimeout())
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
