// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package menuadmin

import (
	"context"
	"strconv"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/zeromicro/go-zero/core/logx"
)

// CreateMenuLogic 负责创建菜单的请求和响应转换。
type CreateMenuLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewCreateMenuLogic 绑定请求上下文和身份服务。
func NewCreateMenuLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateMenuLogic {
	return &CreateMenuLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// CreateMenu 以会话操作者身份创建菜单，仅返回契约允许的字段。
func (l *CreateMenuLogic) CreateMenu(actorID int64, req *types.MenuAdminCreateMenuRequest) (types.MenuAdminWriteData, error) {
	parent, err := menuParent(req.ParentId)
	if err != nil {
		return types.MenuAdminWriteData{}, err
	}
	middleware.MarkDispatch(l.ctx, "identity")
	reply, err := l.svcCtx.Identity.CreateMenu(l.ctx, &identity.MenuAdminCreateMenuRequest{ActorId: actorID, Client: req.Client, ParentId: parent, Title: req.Title, SortOrder: req.SortOrder, Code: req.Code, Kind: req.Kind, Route: req.Route, Icon: req.Icon})
	if err != nil {
		return types.MenuAdminWriteData{}, err
	}
	middleware.MarkAdminChange(l.ctx, reply.GetChange())
	return types.MenuAdminWriteData{Id: strconv.FormatInt(reply.Id, 10)}, nil
}
