package devicequery

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/devicequery"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// GetDeviceHandler 独立授权设备详情，不依赖上一次列表查询。
func GetDeviceHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 路径只提供设备主键，操作者始终取自本人会话。
	query := func(ctx context.Context, actorID int64, req *types.DeviceDetailRequest) (types.DeviceDetailData, error) {
		return devicequery.GetDevice(ctx, s, actorID, req)
	}
	return admin.Query(s, "device.read", nil, query)
}
