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

// ActivateFleetDevice 首次激活设备。
func ActivateFleetDevice(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.FleetActivateRequest) (types.FleetResult, error) {
	var out types.FleetResult
	in := &device.FleetActivateRequest{Access: access}
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	in.Id = &id
	in.EventId = req.EventId
	in.Reason = req.Reason
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.ActivateFleetDevice(ctx, in)
	if err != nil {
		return out, err
	}
	if reply == nil {
		return out, status.ErrUnavailable
	}
	return writeResult(ctx, req.Id, reply)
}
