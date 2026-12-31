package devicelocation

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
)

// GetLocationSetting 查询设备定位设置，按独立的设备 RPC 契约转换参数和结果。
func GetLocationSetting(ctx context.Context, s *svc.ServiceContext, req *types.LocationDevice) (types.LocationSetting, error) {
	var out types.LocationSetting
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	in := &device.LocationDevice{Access: admin.DeviceAccess(ctx), Id: id}
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.GetLocationSetting(ctx, in)
	if err != nil {
		return out, err
	}
	if reply == nil || reply.DeviceId != id {
		return out, status.ErrUnavailable
	}
	out = toLocationSetting(reply)
	return out, nil
}
