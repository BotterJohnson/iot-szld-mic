// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package previewadmin

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/previewadmin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// 预览用户实际权限
func PreviewPermissionHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	// 在校验设备前复核小程序管理权限，避免未经授权的设备探测。
	return admin.JSON(svcCtx, "permission.preview", "", func(ctx context.Context, actorID int64, req *types.PreviewPermissionRequest) (types.PreviewPermissionData, error) {
		if req.Client == "mini" && !admin.Allows(ctx, "mini.manage") {
			return types.PreviewPermissionData{}, status.ErrForbidden
		}
		return previewadmin.NewPreviewPermissionLogic(ctx, svcCtx).PreviewPermission(actorID, req)
	})
}
