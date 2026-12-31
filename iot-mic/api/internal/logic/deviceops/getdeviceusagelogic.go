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

// GetDeviceUsage 汇总并分页查询使用时段。
func GetDeviceUsage(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.OpsListRequest) (types.OpsUsage, error) {
	var out types.OpsUsage
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	if !validPage(req.Page, req.PageSize) {
		return out, status.ErrBadRequest
	}
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.GetDeviceUsage(ctx, &device.OpsListRequest{
		Access: access, DeviceId: id, Page: req.Page, PageSize: req.PageSize,
	})
	if err != nil {
		return out, err
	}
	if reply == nil || reply.Total < int64(len(reply.Items)) || len(reply.Items) > int(req.PageSize) {
		return out, status.ErrUnavailable
	}
	out.Total = reply.Total
	out.CompletedMs = reply.CompletedMs
	out.Unresolved = reply.Unresolved
	out.Items, err = items(reply.Items, mapSession)
	return out, err
}
