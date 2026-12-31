package deviceops

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
)

// GetDeviceSnapshot 读取设备运行快照。
func GetDeviceSnapshot(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.OpsDeviceRequest) (types.OpsSnapshot, error) {
	var out types.OpsSnapshot
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}

	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.GetDeviceSnapshot(ctx, &device.OpsDeviceRequest{
		Access: access, DeviceId: id,
	})
	if err != nil {
		return out, err
	}
	if reply == nil {
		return out, status.ErrUnavailable
	}
	return mapSnapshot(reply), nil
}
