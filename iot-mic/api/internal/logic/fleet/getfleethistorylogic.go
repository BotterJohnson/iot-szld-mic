package fleet

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
)

// GetFleetHistory 查询设备生命周期记录。
func GetFleetHistory(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.FleetHistoryRequest) (types.FleetEvents, error) {
	var out types.FleetEvents
	in := &device.FleetHistoryRequest{Access: access}
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	in.Id = &id
	in.Page = req.Page
	in.PageSize = req.PageSize
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.GetFleetHistory(ctx, in)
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
	out.Items = make([]types.FleetEvent, 0, len(reply.Items))
	for _, item := range reply.Items {
		if item == nil {
			return types.FleetEvents{}, status.ErrUnavailable
		}
		out.Items = append(out.Items, types.FleetEvent{EventId: item.EventId, FromStatus: item.FromStatus, ToStatus: item.ToStatus, OperatorId: optionalID(item.OperatorId), Reason: item.Reason, OccurredAt: item.OccurredAt})
	}
	return out, nil
}
