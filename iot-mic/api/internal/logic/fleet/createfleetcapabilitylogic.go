package fleet

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
)

// CreateFleetCapability 新增能力。
func CreateFleetCapability(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.FleetCapabilityCreateRequest) (types.FleetResult, error) {
	var out types.FleetResult
	in := &device.FleetCapabilityCreateRequest{Access: access}
	in.Code = req.Code
	in.Name = req.Name
	if req.Enabled == nil {
		return out, status.ErrBadRequest
	}
	in.Enabled = req.Enabled
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.CreateFleetCapability(ctx, in)
	if err != nil {
		return out, err
	}
	if reply == nil {
		return out, status.ErrUnavailable
	}
	return writeResult(ctx, "", reply)
}
