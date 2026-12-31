package fleet

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
)

// ImportFleetDevices 逐行导入设备并生成建档事件。
func ImportFleetDevices(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.FleetImportRequest) (types.FleetImportData, error) {
	var out types.FleetImportData
	in := &device.FleetImportRequest{Access: access}
	if len(req.Rows) == 0 || len(req.Rows) > 200 {
		return out, status.ErrBadRequest
	}
	for _, row := range req.Rows {
		values, err := fields(row)
		// 单行主键不合法时保留原行号，交由逐行校验返回 invalid。
		if err != nil {
			values = &device.FleetFields{}
		}
		in.Rows = append(in.Rows, values)
	}
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.ImportFleetDevices(ctx, in)
	if err != nil {
		return out, err
	}
	if reply == nil {
		return out, status.ErrUnavailable
	}
	return importResult(ctx, len(req.Rows), reply)
}
