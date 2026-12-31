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

// ListLocationReviews 查询疑似位置变化，按独立的设备 RPC 契约转换参数和结果。
func ListLocationReviews(ctx context.Context, s *svc.ServiceContext, req *types.LocationReviewQuery) (types.LocationReviews, error) {
	var out types.LocationReviews
	var deviceId *int64
	if req.DeviceId != "" {
		parsed, err := request.ParseID(req.DeviceId)
		if err != nil {
			return out, err
		}
		deviceId = &parsed
	}
	if req.Page < 1 || req.PageSize < 1 || req.PageSize > 100 {
		return out, status.ErrBadRequest
	}
	in := &device.LocationReviewQuery{Access: admin.DeviceAccess(ctx), DeviceId: deviceId, Status: req.Status, Page: req.Page, PageSize: req.PageSize}
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.ListLocationReviews(ctx, in)
	if err != nil {
		return out, err
	}
	if reply == nil || reply.Total < int64(len(reply.Items)) || len(reply.Items) > int(req.PageSize) {
		return out, status.ErrUnavailable
	}
	out.Total = reply.Total
	out.Items = make([]types.LocationReview, 0, len(reply.Items))
	for _, item := range reply.Items {
		if item == nil || deviceId != nil && *deviceId != item.DeviceId || item.Previous == nil || item.Current == nil {
			return types.LocationReviews{}, status.ErrUnavailable
		}
		out.Items = append(out.Items, toLocationReview(item))
	}
	return out, nil
}
