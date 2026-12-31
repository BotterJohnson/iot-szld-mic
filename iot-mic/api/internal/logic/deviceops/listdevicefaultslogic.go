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

// ListDeviceFaults 分页查询人工故障反馈。
func ListDeviceFaults(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.OpsListRequest) (types.OpsFaultList, error) {
	var out types.OpsFaultList
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	if !validPage(req.Page, req.PageSize) {
		return out, status.ErrBadRequest
	}
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.ListDeviceFaults(ctx, &device.OpsListRequest{
		Access: access, DeviceId: id, Page: req.Page, PageSize: req.PageSize,
	})
	if err != nil {
		return out, err
	}
	if reply == nil || reply.Total < int64(len(reply.Items)) || len(reply.Items) > int(req.PageSize) {
		return out, status.ErrUnavailable
	}
	out.Total = reply.Total

	out.Items, err = items(reply.Items, mapFault)
	return out, err
}
