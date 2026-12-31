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

// ListLocationTasks 查询设备定位任务，按独立的设备 RPC 契约转换参数和结果。
func ListLocationTasks(ctx context.Context, s *svc.ServiceContext, req *types.LocationTaskQuery) (types.LocationTasks, error) {
	var out types.LocationTasks
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	if req.Page < 1 || req.PageSize < 1 || req.PageSize > 100 {
		return out, status.ErrBadRequest
	}
	in := &device.LocationTaskQuery{Access: admin.DeviceAccess(ctx), Id: id, RequestId: req.RequestId, Page: req.Page, PageSize: req.PageSize}
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.ListLocationTasks(ctx, in)
	if err != nil {
		return out, err
	}
	if reply == nil || reply.Total < int64(len(reply.Items)) || len(reply.Items) > int(req.PageSize) {
		return out, status.ErrUnavailable
	}
	out.Total = reply.Total
	out.Items = make([]types.LocationTask, 0, len(reply.Items))
	for _, item := range reply.Items {
		if item == nil || item.DeviceId != id {
			return types.LocationTasks{}, status.ErrUnavailable
		}
		out.Items = append(out.Items, toLocationTask(item))
	}
	return out, nil
}
