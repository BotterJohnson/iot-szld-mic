// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package menuadmin

import (
	"context"
	"strconv"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/zeromicro/go-zero/core/logx"
)

// UpdatePermissionLogic 负责编辑动作名称的请求和响应转换。
type UpdatePermissionLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewUpdatePermissionLogic 绑定请求上下文和身份服务。
func NewUpdatePermissionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdatePermissionLogic {
	return &UpdatePermissionLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// UpdatePermission 以会话操作者身份编辑动作名称，仅返回契约允许的字段。
func (l *UpdatePermissionLogic) UpdatePermission(actorID int64, req *types.MenuAdminUpdatePermissionRequest) (types.MenuAdminWriteData, error) {
	id, err := request.ParseID(req.Id)
	if err != nil {
		return types.MenuAdminWriteData{}, err
	}
	middleware.MarkDispatch(l.ctx, "identity")
	reply, err := l.svcCtx.Identity.UpdatePermission(l.ctx, &identity.MenuAdminUpdatePermissionRequest{ActorId: actorID, Client: req.Client, Id: id, Name: req.Name})
	if err != nil {
		return types.MenuAdminWriteData{}, err
	}
	middleware.MarkAdminChange(l.ctx, reply.GetChange())
	return types.MenuAdminWriteData{Id: strconv.FormatInt(reply.Id, 10)}, nil
}
