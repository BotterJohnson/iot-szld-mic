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

// SetUserStatusLogic 启用或停用账号。
type SetUserStatusLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewSetUserStatusLogic 绑定当前请求和身份服务客户端。
func NewSetUserStatusLogic(ctx context.Context, s *svc.ServiceContext) *SetUserStatusLogic {
	return &SetUserStatusLogic{ctx: ctx, svcCtx: s, Logger: logx.WithContext(ctx)}
}

// SetUserStatus 启用或停用账号，只传递契约中声明的业务字段。
func (l *SetUserStatusLogic) SetUserStatus(actorID int64, req *types.UserAdminStatusRequest) (types.UserAdminWriteData, error) {
	var out types.UserAdminWriteData
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	middleware.MarkDispatch(l.ctx, "identity")
	reply, err := l.svcCtx.Identity.SetUserStatus(l.ctx, &identity.UserAdminStatusRequest{ActorId: actorID, Client: req.Client, Id: id, Enabled: req.Enabled})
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
