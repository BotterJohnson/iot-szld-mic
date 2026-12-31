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

// GetLocationCalendar 查询九十天定位日历，按独立的设备 RPC 契约转换参数和结果。
func GetLocationCalendar(ctx context.Context, s *svc.ServiceContext, req *types.LocationDevice) (types.LocationCalendar, error) {
	var out types.LocationCalendar
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	in := &device.LocationDevice{Access: admin.DeviceAccess(ctx), Id: id}
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.GetLocationCalendar(ctx, in)
	if err != nil {
		return out, err
	}
	if reply == nil || len(reply.Days) != 90 {
		return out, status.ErrUnavailable
	}
	out.Today = reply.Today
	out.Days = make([]types.LocationDay, 0, len(reply.Days))
	for _, item := range reply.Days {
		if item == nil {
			return types.LocationCalendar{}, status.ErrUnavailable
		}
		out.Days = append(out.Days, toLocationDay(item))
	}
	return out, nil
}
