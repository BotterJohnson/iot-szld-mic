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

// ListPermissionsLogic 负责查询动作字典的请求和响应转换。
type ListPermissionsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewListPermissionsLogic 绑定请求上下文和身份服务。
func NewListPermissionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListPermissionsLogic {
	return &ListPermissionsLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// ListPermissions 以会话操作者身份查询动作字典，仅返回契约允许的字段。
func (l *ListPermissionsLogic) ListPermissions(actorID int64, req *types.MenuAdminListRequest) (types.MenuAdminPermissionsData, error) {
	middleware.MarkDispatch(l.ctx, "identity")
	reply, err := l.svcCtx.Identity.ListPermissions(l.ctx, &identity.MenuAdminListRequest{ActorId: actorID, Client: req.Client})
	if err != nil {
		return types.MenuAdminPermissionsData{}, err
	}
	out := types.MenuAdminPermissionsData{Items: make([]types.MenuAdminPermission, 0, len(reply.Items))}
	for _, row := range reply.Items {
		item := types.MenuAdminPermission{Id: strconv.FormatInt(row.Id, 10), Client: row.Client, Code: row.Code, Enabled: row.Enabled, Name: row.Name, Resource: row.Resource, Action: row.Action}

		out.Items = append(out.Items, item)
	}
	return out, nil
}
