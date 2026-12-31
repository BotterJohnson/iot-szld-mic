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

// SetFleetDefault 确认型号能力默认设置。
func SetFleetDefault(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.FleetConfirmDefaultRequest) (types.FleetResult, error) {
	var out types.FleetResult
	in := &device.FleetConfirmDefaultRequest{Access: access}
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
	in.Confirmation = req.Confirmation
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.SetFleetDefault(ctx, in)
	if err != nil {
		return out, err
	}
	if reply == nil {
		return out, status.ErrUnavailable
	}
	return writeResult(ctx, req.Id, reply)
}
