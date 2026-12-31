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

// SetFleetOverride 设置单机例外。
func SetFleetOverride(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.FleetOverrideRequest) (types.FleetResult, error) {
	var out types.FleetResult
	in := &device.FleetOverrideRequest{Access: access}
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	in.Id = &id
	capabilityId, err := request.ParseID(req.CapabilityId)
	if err != nil {
		return out, err
	}
	in.CapabilityId = &capabilityId
	if req.Enabled == nil {
		return out, status.ErrBadRequest
	}
	in.Enabled = req.Enabled
	in.Reason = req.Reason
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.SetFleetOverride(ctx, in)
	if err != nil {
		return out, err
	}
	if reply == nil {
		return out, status.ErrUnavailable
	}
	return writeResult(ctx, req.Id, reply)
}
