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

// ListDeviceCommands 按请求号回查或分页查询通信记录。
func ListDeviceCommands(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.OpsCommandsRequest) (types.OpsCommandList, error) {
	var out types.OpsCommandList
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	if !validPage(req.Page, req.PageSize) || req.RequestId != "" && !requestKey.MatchString(req.RequestId) {
		return out, status.ErrBadRequest
	}
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.ListDeviceCommands(ctx, &device.OpsCommandsRequest{
		Access: access, DeviceId: id, Page: req.Page, PageSize: req.PageSize, RequestId: req.RequestId,
	})
	if err != nil {
		return out, err
	}
	if reply == nil || reply.Total < int64(len(reply.Items)) || len(reply.Items) > int(req.PageSize) {
		return out, status.ErrUnavailable
	}
	out.Total = reply.Total

	out.Items, err = items(reply.Items, mapCommand)
	return out, err
}
