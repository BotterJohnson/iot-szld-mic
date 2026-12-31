package fleet

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/fleet"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// SetFleetStatusHandler 按本次会话权限禁用或恢复设备。
func SetFleetStatusHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 仅读取本次鉴权结果，禁止从外部传入操作者和范围。
	run := func(ctx context.Context, _ int64, req *types.FleetStatusRequest) (types.FleetResult, error) {
		out, err := fleet.SetFleetStatus(ctx, s, admin.DeviceAccess(ctx), req)
		if err == nil {
			admin.Target(ctx, out.Id)
		}
		return out, err
	}
	return admin.JSON(s, "device.status", "device", run)
}
