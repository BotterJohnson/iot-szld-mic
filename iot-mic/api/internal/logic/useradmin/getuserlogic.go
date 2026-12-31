package useradmin

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/zeromicro/go-zero/core/logx"
)

// GetUserLogic 读取管理端账号详情及资料。
type GetUserLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewGetUserLogic 绑定当前请求和身份服务客户端。
func NewGetUserLogic(ctx context.Context, s *svc.ServiceContext) *GetUserLogic {
	return &GetUserLogic{ctx: ctx, svcCtx: s, Logger: logx.WithContext(ctx)}
}

// GetUser 读取管理端账号详情及资料，只传递契约中声明的业务字段。
func (l *GetUserLogic) GetUser(actorID int64, req *types.UserAdminGetRequest) (types.UserAdminDetailData, error) {
	var out types.UserAdminDetailData
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	middleware.MarkDispatch(l.ctx, "identity")
	reply, err := l.svcCtx.Identity.GetUser(l.ctx, &identity.UserAdminGetRequest{ActorId: actorID, Client: req.Client, Id: id})
	if err != nil {
		return out, err
	}
	if reply == nil || reply.User == nil || reply.User.Id != id || reply.User.Client != req.Client {
		return out, status.ErrUnavailable
	}
	out.User = userItem(reply.User)
	out.Profile = profileOutput(reply.Profile)
	return out, nil
}
