package fleet

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/fleet"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// ScanFleetCodeHandler 按本次会话权限扫码回查原档案。
func ScanFleetCodeHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 仅读取本次鉴权结果，禁止从外部传入操作者和范围。
	run := func(ctx context.Context, _ int64, req *types.FleetScanRequest) (types.FleetDevice, error) {
		return fleet.ScanFleetCode(ctx, s, admin.DeviceAccess(ctx), req)
	}
	return admin.JSON(s, "device.read", "", run)
}
