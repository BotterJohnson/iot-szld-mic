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

// UpdateUserLogic 更新账号和资料。
type UpdateUserLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewUpdateUserLogic 绑定当前请求和身份服务客户端。
func NewUpdateUserLogic(ctx context.Context, s *svc.ServiceContext) *UpdateUserLogic {
	return &UpdateUserLogic{ctx: ctx, svcCtx: s, Logger: logx.WithContext(ctx)}
}

// UpdateUser 更新账号和资料，只传递契约中声明的业务字段。
func (l *UpdateUserLogic) UpdateUser(actorID int64, req *types.UserAdminUpdateRequest) (types.UserAdminWriteData, error) {
	var out types.UserAdminWriteData
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	middleware.MarkDispatch(l.ctx, "identity")
	reply, err := l.svcCtx.Identity.UpdateUser(l.ctx, &identity.UserAdminUpdateRequest{ActorId: actorID, Client: req.Client, Id: id, Username: req.Username, DisplayName: req.DisplayName, Mobile: req.Mobile, Profile: profileInput(req.Profile)})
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
