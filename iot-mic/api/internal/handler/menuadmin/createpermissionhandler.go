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

// CreatePermissionHandler 绑定创建动作的独立动作权限。
func CreatePermissionHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	// 管理小程序时额外检查入口权限，操作者仅从本次会话获取。
	return admin.JSON(svcCtx, "permission.create", "permission", func(ctx context.Context, actorID int64, req *types.MenuAdminCreatePermissionRequest) (types.MenuAdminWriteData, error) {
		if req.Client != "web" && req.Client != "mini" {
			return types.MenuAdminWriteData{}, status.ErrBadRequest
		}
		if req.Client == "mini" && !admin.Allows(ctx, "mini.manage") {
			return types.MenuAdminWriteData{}, status.ErrForbidden
		}
		data, err := menuadmin.NewCreatePermissionLogic(ctx, svcCtx).CreatePermission(actorID, req)
		if err == nil {
			admin.Target(ctx, data.Id)
		}
		return data, err
	})
}
