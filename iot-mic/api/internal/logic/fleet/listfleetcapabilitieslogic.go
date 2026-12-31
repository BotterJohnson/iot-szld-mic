package fleet

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
)

// ListFleetCapabilities 查询全局能力字典。
func ListFleetCapabilities(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *struct{}) (types.FleetCapabilities, error) {
	var out types.FleetCapabilities
	in := &device.FleetDirectoryRequest{Access: access}
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.ListFleetCapabilities(ctx, in)
	if err != nil {
		return out, err
	}
	if reply == nil {
		return out, status.ErrUnavailable
	}
	return capabilityList(reply)
}
