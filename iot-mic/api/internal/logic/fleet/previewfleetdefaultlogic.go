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

// PreviewFleetDefault 预览型号能力变更影响。
func PreviewFleetDefault(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.FleetDefaultRequest) (types.FleetImpact, error) {
	var out types.FleetImpact
	in := &device.FleetDefaultRequest{Access: access}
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
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.PreviewFleetDefault(ctx, in)
	if err != nil {
		return out, err
	}
	if reply == nil {
		return out, status.ErrUnavailable
	}
	out.Affected, out.Confirmation = reply.Affected, reply.Confirmation
	return out, nil
}
