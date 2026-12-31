// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package menuadmin

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/menuadmin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// ListPermissionsHandler 绑定查询动作字典的独立动作权限。
func ListPermissionsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	// 管理小程序时额外检查入口权限，操作者仅从本次会话获取。
	return admin.Query(svcCtx, "permission.read", []string{"client"}, func(ctx context.Context, actorID int64, req *types.MenuAdminListRequest) (types.MenuAdminPermissionsData, error) {
		if req.Client != "web" && req.Client != "mini" {
			return types.MenuAdminPermissionsData{}, status.ErrBadRequest
		}
		if req.Client == "mini" && !admin.Allows(ctx, "mini.manage") {
			return types.MenuAdminPermissionsData{}, status.ErrForbidden
		}
		return menuadmin.NewListPermissionsLogic(ctx, svcCtx).ListPermissions(actorID, req)
	})
}
