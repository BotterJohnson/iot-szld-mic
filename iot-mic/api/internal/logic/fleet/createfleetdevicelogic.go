package fleet

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
)

// CreateFleetDevice 新建设备档案。
func CreateFleetDevice(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.FleetCreateRequest) (types.FleetResult, error) {
	var out types.FleetResult
	in := &device.FleetCreateRequest{Access: access}
	values, err := fields(req.Fields)
	if err != nil {
		return out, err
	}
	in.Fields = values
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.CreateFleetDevice(ctx, in)
	if err != nil {
		return out, err
	}
	if reply == nil {
		return out, status.ErrUnavailable
	}
	return writeResult(ctx, "", reply)
}
