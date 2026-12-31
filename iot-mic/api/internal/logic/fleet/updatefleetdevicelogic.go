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

// UpdateFleetDevice 修改设备档案。
func UpdateFleetDevice(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.FleetUpdateRequest) (types.FleetResult, error) {
	var out types.FleetResult
	in := &device.FleetUpdateRequest{Access: access}
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	in.Id = &id
	values, err := fields(req.Fields)
	if err != nil {
		return out, err
	}
	in.Fields = values
	in.Confirmation = req.Confirmation
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.UpdateFleetDevice(ctx, in)
	if err != nil {
		return out, err
	}
	if reply == nil {
		return out, status.ErrUnavailable
	}
	return writeResult(ctx, req.Id, reply)
}
