package fleet

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
)

// ExportFleetDevices 按范围和字段导出档案。
func ExportFleetDevices(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.FleetSearchRequest) (types.FleetExportData, error) {
	var out types.FleetExportData
	in, err := searchRequest(access, req)
	if err != nil {
		return out, err
	}
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.ExportFleetDevices(ctx, in)
	if err != nil {
		return out, err
	}
	if reply == nil {
		return out, status.ErrUnavailable
	}
	out.Total, out.Csv = reply.Total, reply.Csv
	return out, nil
}
