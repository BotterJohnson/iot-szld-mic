package fleet

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
)

// ScanFleetCode 扫码回查原档案。
func ScanFleetCode(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.FleetScanRequest) (types.FleetDevice, error) {
	var out types.FleetDevice
	in := &device.FleetScanRequest{Access: access}
	in.Payload = req.Payload
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.ScanFleetCode(ctx, in)
	if err != nil {
		return out, err
	}
	if reply == nil {
		return out, status.ErrUnavailable
	}
	return profile(reply), nil
}
