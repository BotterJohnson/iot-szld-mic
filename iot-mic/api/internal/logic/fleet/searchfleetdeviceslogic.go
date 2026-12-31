package fleet

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
)

// SearchFleetDevices 组合筛选有权查看的设备。
func SearchFleetDevices(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.FleetSearchRequest) (types.FleetPage, error) {
	var out types.FleetPage
	in, err := searchRequest(access, req)
	if err != nil {
		return out, err
	}
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.SearchFleetDevices(ctx, in)
	if err != nil {
		return out, err
	}
	if reply == nil {
		return out, status.ErrUnavailable
	}
	if reply.Total < int64(len(reply.Items)) || len(reply.Items) > 100 {
		return out, status.ErrUnavailable
	}
	out.Total = reply.Total
	out.Items = make([]types.FleetDevice, 0, len(reply.Items))
	for _, item := range reply.Items {
		if item == nil {
			return types.FleetPage{}, status.ErrUnavailable
		}
		out.Items = append(out.Items, profile(item))
	}
	return out, nil
}
