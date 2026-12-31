package fleet

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/fleet"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// SearchFleetDevicesHandler 按本次会话权限组合筛选有权查看的设备。
func SearchFleetDevicesHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 仅读取本次鉴权结果，禁止从外部传入操作者和范围。
	run := func(ctx context.Context, _ int64, req *types.FleetSearchRequest) (types.FleetPage, error) {
		return fleet.SearchFleetDevices(ctx, s, admin.DeviceAccess(ctx), req)
	}
	return admin.JSON(s, "device.read", "", run)
}
