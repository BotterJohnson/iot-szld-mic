package devicelocation

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
)

// ListLocationPolicies 分页查询定位策略与当月用量，按独立的设备 RPC 契约转换参数和结果。
func ListLocationPolicies(ctx context.Context, s *svc.ServiceContext, req *types.LocationPage) (types.LocationPolicies, error) {
	var out types.LocationPolicies
	if req.Page < 1 || req.PageSize < 1 || req.PageSize > 100 {
		return out, status.ErrBadRequest
	}
	in := &device.LocationPage{Access: admin.DeviceAccess(ctx), Page: req.Page, PageSize: req.PageSize}
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.ListLocationPolicies(ctx, in)
	if err != nil {
		return out, err
	}
	if reply == nil || reply.Total < int64(len(reply.Items)) || len(reply.Items) > int(req.PageSize) {
		return out, status.ErrUnavailable
	}
	out.Total = reply.Total
	out.Items = make([]types.LocationPolicy, 0, len(reply.Items))
	for _, item := range reply.Items {
		if item == nil {
			return types.LocationPolicies{}, status.ErrUnavailable
		}
		out.Items = append(out.Items, toLocationPolicy(item))
	}
	return out, nil
}
