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

// RequestLocation 按请求号发起手动定位，按独立的设备 RPC 契约转换参数和结果。
func RequestLocation(ctx context.Context, s *svc.ServiceContext, req *types.LocationManual) (types.LocationTask, error) {
	var out types.LocationTask
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	if req.RequestId == "" {
		return out, status.ErrBadRequest
	}
	in := &device.LocationManual{Access: admin.DeviceAccess(ctx), Id: id, RequestId: req.RequestId}
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.RequestLocation(ctx, in)
	if err != nil {
		return out, err
	}
	if reply == nil || reply.DeviceId != id || reply.RequestId != req.RequestId {
		return out, status.ErrUnavailable
	}
	out = toLocationTask(reply)
	return out, nil
}
