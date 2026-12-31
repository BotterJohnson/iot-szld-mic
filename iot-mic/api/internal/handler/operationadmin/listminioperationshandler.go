// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package operationadmin

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/operationadmin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// 查询小程序设备操作
func ListMiniOperationsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	// 三项权限同时有效才可按本人授权范围读取小程序设备操作记录。
	query := func(ctx context.Context, actorID int64, req *types.OperationAdminRequest) (types.OperationAdminData, error) {
		if !admin.Allows(ctx, "mini.manage") || !admin.Allows(ctx, "device_scope.read") {
			return types.OperationAdminData{}, status.ErrForbidden
		}
		return operationadmin.NewListMiniOperationsLogic(ctx, svcCtx).ListMiniOperations(actorID, req)
	}
	return admin.Query(svcCtx, "mini.operations", []string{"userId", "deviceId", "page", "pageSize"}, query)
}
