package fleet

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/fleet"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// ExportFleetDevicesHandler 按本次会话的设备范围和可读字段导出档案。
func ExportFleetDevicesHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 仅读取本次鉴权结果，禁止从外部传入操作者和范围。
	run := func(ctx context.Context, _ int64, req *types.FleetSearchRequest) (types.FleetExportData, error) {
		return fleet.ExportFleetDevices(ctx, s, admin.DeviceAccess(ctx), req)
	}
	return admin.JSON(s, "device.export", "device_export", run)
}
