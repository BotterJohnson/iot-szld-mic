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

// GetFleetDevice 读取有权查看的设备档案。
func GetFleetDevice(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.FleetTargetRequest) (types.FleetDevice, error) {
	var out types.FleetDevice
	in := &device.FleetTargetRequest{Access: access}
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	in.Id = &id
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.GetFleetDevice(ctx, in)
	if err != nil {
		return out, err
	}
	if reply == nil {
		return out, status.ErrUnavailable
	}
	if reply.Id != id {
		return out, status.ErrUnavailable
	}
	return profile(reply), nil
}
