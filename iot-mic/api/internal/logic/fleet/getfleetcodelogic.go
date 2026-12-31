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

// GetFleetCode 生成设备二维码。
func GetFleetCode(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.FleetCodeRequest) (types.FleetCode, error) {
	var out types.FleetCode
	in := &device.FleetCodeRequest{Access: access}
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	in.Id = &id
	in.Field = req.Field
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.GetFleetCode(ctx, in)
	if err != nil {
		return out, err
	}
	if reply == nil {
		return out, status.ErrUnavailable
	}
	out.Payload, out.PngBase64 = reply.Payload, reply.PngBase64
	return out, nil
}
