// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package roleadmin

import (
	"context"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

// ListRolesLogic 按入口分页查询角色。
type ListRolesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 按入口分页查询角色
func NewListRolesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListRolesLogic {
	return &ListRolesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// ListRoles 转换角色契约参数并调用身份服务。
func (l *ListRolesLogic) ListRoles(actorID int64, req *types.RoleAdminListRequest) (types.RoleAdminList, error) {
	page, size := 1, 20
	if req.Page != nil {
		page = *req.Page
	}
	if req.PageSize != nil {
		size = *req.PageSize
	}
	if page < 1 || page > 2147483647 || size < 1 || size > 100 {
		return types.RoleAdminList{}, status.ErrBadRequest
	}
	middleware.MarkDispatch(l.ctx, "identity")
	reply, err := l.svcCtx.Identity.ListRoles(l.ctx, &identity.RoleAdminListRequest{ActorId: actorID, Client: req.Client, Page: int32(page), PageSize: int32(size)})
	if err != nil {
		return types.RoleAdminList{}, err
	}
	data := types.RoleAdminList{Items: make([]types.RoleAdminItem, 0, len(reply.Items)), Total: reply.Total}
	for _, item := range reply.Items {
		data.Items = append(data.Items, roleItem(item))
	}
	return data, nil
}
