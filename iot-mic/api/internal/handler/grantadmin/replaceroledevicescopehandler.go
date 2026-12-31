// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package grantadmin

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/grantadmin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// 替换角色设备范围
func ReplaceRoleDeviceScopeHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	// 在调用目标服务前检查目标端和额外授权。
	return admin.JSON(svcCtx, "device_scope.update", "role", func(ctx context.Context, actorID int64, req *types.GrantAdminReplaceScopeRequest) (types.GrantAdminDeviceScopeData, error) {
		if req.Client == "mini" && !admin.Allows(ctx, "mini.manage") || req.DeviceScope == "all" && !admin.Allows(ctx, "device_scope.all") {
			return types.GrantAdminDeviceScopeData{}, status.ErrForbidden
		}
		return grantadmin.NewReplaceRoleDeviceScopeLogic(ctx, svcCtx).ReplaceRoleDeviceScope(actorID, req)
	})
}
