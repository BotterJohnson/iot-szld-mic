package deviceota

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
)

// GetOtaTask 查看传输进度和心跳证据。
func GetOtaTask(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.OtaTaskQuery) (types.OtaTaskView, error) {
	var out types.OtaTaskView
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	middleware.MarkDispatch(ctx, "device")
	v, err := s.Device.GetOtaTask(ctx, &device.OtaTaskQuery{Access: access, Id: id, PendingOnly: req.PendingOnly})
	if err != nil {
		return out, err
	}
	if v == nil {
		return out, status.ErrUnavailable
	}
	if v.Id != id {
		return out, status.ErrUnavailable
	}
	return taskView(v)
}
