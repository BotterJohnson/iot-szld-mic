package fleet

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/fleet"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// ImportFleetDevicesHandler 按本次会话权限逐行导入设备并生成建档事件。
func ImportFleetDevicesHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 仅读取本次鉴权结果，禁止从外部传入操作者和范围。
	run := func(ctx context.Context, _ int64, req *types.FleetImportRequest) (types.FleetImportData, error) {
		return fleet.ImportFleetDevices(ctx, s, admin.DeviceAccess(ctx), req)
	}
	return admin.JSON(s, "device.import", "device_import", run)
}
