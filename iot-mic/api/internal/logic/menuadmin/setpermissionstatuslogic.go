// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package menuadmin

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

// SetPermissionStatusLogic 负责启停动作的请求和响应转换。
type SetPermissionStatusLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewSetPermissionStatusLogic 绑定请求上下文和身份服务。
func NewSetPermissionStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetPermissionStatusLogic {
	return &SetPermissionStatusLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// SetPermissionStatus 以会话操作者身份启停动作，仅返回契约允许的字段。
func (l *SetPermissionStatusLogic) SetPermissionStatus(actorID int64, req *types.MenuAdminStatusRequest) (types.MenuAdminWriteData, error) {
	id, err := request.ParseID(req.Id)
	if err != nil {
		return types.MenuAdminWriteData{}, err
	}
	if req.Enabled == nil {
		return types.MenuAdminWriteData{}, status.ErrBadRequest
	}
	middleware.MarkDispatch(l.ctx, "identity")
	reply, err := l.svcCtx.Identity.SetPermissionStatus(l.ctx, &identity.MenuAdminStatusRequest{ActorId: actorID, Client: req.Client, Id: id, Enabled: req.Enabled})
	if err != nil {
		return types.MenuAdminWriteData{}, err
	}
	middleware.MarkAdminChange(l.ctx, reply.GetChange())
	return types.MenuAdminWriteData{Id: strconv.FormatInt(reply.Id, 10)}, nil
}
