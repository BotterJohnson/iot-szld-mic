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

// GetDeviceTimeline 查询采样心跳和在线区间。
func GetDeviceTimeline(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.OpsWindowRequest) (types.OpsTimeline, error) {
	var out types.OpsTimeline
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	if req.FromMs <= 0 || req.ToMs <= req.FromMs || req.ToMs-req.FromMs > 31*24*3600*1000 {
		return out, status.ErrBadRequest
	}
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.GetDeviceTimeline(ctx, &device.OpsWindowRequest{
		Access: access, DeviceId: id, FromMs: req.FromMs, ToMs: req.ToMs,
	})
	if err != nil {
		return out, err
	}
	if reply == nil {
		return out, status.ErrUnavailable
	}
	out.Samples, err = items(reply.Samples, mapHeartbeat)
	if err != nil {
		return out, err
	}
	out.Periods, err = items(reply.Periods, mapPeriod)
	return out, err
}
