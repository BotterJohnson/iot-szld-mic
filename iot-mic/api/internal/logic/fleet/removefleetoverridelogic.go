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

// RemoveFleetOverride 恢复当前型号默认值。
func RemoveFleetOverride(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.FleetResetRequest) (types.FleetResult, error) {
	var out types.FleetResult
	in := &device.FleetResetRequest{Access: access}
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
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.RemoveFleetOverride(ctx, in)
	if err != nil {
		return out, err
	}
	if reply == nil {
		return out, status.ErrUnavailable
	}
	return writeResult(ctx, req.Id, reply)
}
