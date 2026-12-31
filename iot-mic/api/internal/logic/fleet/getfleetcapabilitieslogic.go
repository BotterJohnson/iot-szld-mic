package fleet

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
)

// GetFleetCapabilities 查看单机能力。
func GetFleetCapabilities(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.FleetTargetRequest) (types.FleetCapabilities, error) {
	var out types.FleetCapabilities
	in := &device.FleetTargetRequest{Access: access}
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	in.Id = &id
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.GetFleetCapabilities(ctx, in)
	if err != nil {
		return out, err
	}
	if reply == nil {
		return out, status.ErrUnavailable
	}
	return capabilityList(reply)
}
