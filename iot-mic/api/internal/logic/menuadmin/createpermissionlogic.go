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

// CreatePermissionLogic 负责创建动作的请求和响应转换。
type CreatePermissionLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewCreatePermissionLogic 绑定请求上下文和身份服务。
func NewCreatePermissionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreatePermissionLogic {
	return &CreatePermissionLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// CreatePermission 以会话操作者身份创建动作，仅返回契约允许的字段。
func (l *CreatePermissionLogic) CreatePermission(actorID int64, req *types.MenuAdminCreatePermissionRequest) (types.MenuAdminWriteData, error) {
	middleware.MarkDispatch(l.ctx, "identity")
	reply, err := l.svcCtx.Identity.CreatePermission(l.ctx, &identity.MenuAdminCreatePermissionRequest{ActorId: actorID, Client: req.Client, Resource: req.Resource, Action: req.Action, Name: req.Name})
	if err != nil {
		return types.MenuAdminWriteData{}, err
	}
	middleware.MarkAdminChange(l.ctx, reply.GetChange())
	return types.MenuAdminWriteData{Id: strconv.FormatInt(reply.Id, 10)}, nil
}
