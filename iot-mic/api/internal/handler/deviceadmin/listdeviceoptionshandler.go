// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package deviceadmin

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/deviceadmin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// ListDeviceOptionsHandler 只接收搜索条件和分页，操作者取自已核验会话。
func ListDeviceOptionsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	// 搜索范围由身份服务根据本次操作者确定。
	query := func(ctx context.Context, actorID int64, req *types.DeviceAdminOptionsRequest) (types.DeviceAdminOptionsData, error) {
		return deviceadmin.NewListDeviceOptionsLogic(ctx, svcCtx).ListDeviceOptions(actorID, req)
	}
	return admin.Query(svcCtx, "device_scope.read", []string{"keyword", "page", "pageSize"}, query)
}
