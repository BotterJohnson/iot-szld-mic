package fleet

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/fleet"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// GetFleetDeviceHandler 按本次会话权限读取有权查看的设备档案。
func GetFleetDeviceHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 仅读取本次鉴权结果，禁止从外部传入操作者和范围。
	run := func(ctx context.Context, _ int64, req *types.FleetTargetRequest) (types.FleetDevice, error) {
		return fleet.GetFleetDevice(ctx, s, admin.DeviceAccess(ctx), req)
	}
	return admin.Query(s, "device.read", nil, run)
}
