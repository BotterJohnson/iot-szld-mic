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

// SetMenuStatusLogic 负责启停菜单的请求和响应转换。
type SetMenuStatusLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewSetMenuStatusLogic 绑定请求上下文和身份服务。
func NewSetMenuStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetMenuStatusLogic {
	return &SetMenuStatusLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// SetMenuStatus 以会话操作者身份启停菜单，仅返回契约允许的字段。
func (l *SetMenuStatusLogic) SetMenuStatus(actorID int64, req *types.MenuAdminStatusRequest) (types.MenuAdminWriteData, error) {
	id, err := request.ParseID(req.Id)
	if err != nil {
		return types.MenuAdminWriteData{}, err
	}
	if req.Enabled == nil {
		return types.MenuAdminWriteData{}, status.ErrBadRequest
	}
	middleware.MarkDispatch(l.ctx, "identity")
	reply, err := l.svcCtx.Identity.SetMenuStatus(l.ctx, &identity.MenuAdminStatusRequest{ActorId: actorID, Client: req.Client, Id: id, Enabled: req.Enabled})
	if err != nil {
		return types.MenuAdminWriteData{}, err
	}
	middleware.MarkAdminChange(l.ctx, reply.GetChange())
	return types.MenuAdminWriteData{Id: strconv.FormatInt(reply.Id, 10)}, nil
}
