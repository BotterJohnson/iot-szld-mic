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

// UpdateMenuLogic 负责编辑菜单的请求和响应转换。
type UpdateMenuLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewUpdateMenuLogic 绑定请求上下文和身份服务。
func NewUpdateMenuLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateMenuLogic {
	return &UpdateMenuLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// UpdateMenu 以会话操作者身份编辑菜单，仅返回契约允许的字段。
func (l *UpdateMenuLogic) UpdateMenu(actorID int64, req *types.MenuAdminUpdateMenuRequest) (types.MenuAdminWriteData, error) {
	id, err := request.ParseID(req.Id)
	if err != nil {
		return types.MenuAdminWriteData{}, err
	}
	if req.ParentId == nil || req.Icon == nil || req.Route == nil || req.SortOrder == nil {
		return types.MenuAdminWriteData{}, status.ErrBadRequest
	}
	parent, err := menuParent(req.ParentId)
	if err != nil {
		return types.MenuAdminWriteData{}, err
	}
	middleware.MarkDispatch(l.ctx, "identity")
	reply, err := l.svcCtx.Identity.UpdateMenu(l.ctx, &identity.MenuAdminUpdateMenuRequest{ActorId: actorID, Client: req.Client, Id: id, ParentId: parent, Title: req.Title, SortOrder: req.SortOrder, Route: *req.Route, Icon: *req.Icon})
	if err != nil {
		return types.MenuAdminWriteData{}, err
	}
	middleware.MarkAdminChange(l.ctx, reply.GetChange())
	return types.MenuAdminWriteData{Id: strconv.FormatInt(reply.Id, 10)}, nil
}
