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

// UpdateLocationPolicy 更新策略、总开关与月预算，按独立的设备 RPC 契约转换参数和结果。
func UpdateLocationPolicy(ctx context.Context, s *svc.ServiceContext, req *types.LocationEditPolicy) (types.LocationSaved, error) {
	var out types.LocationSaved
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	if req.Enabled == nil || req.MonthlyLimit == nil || *req.MonthlyLimit < 0 || req.IntervalDays <= 0 || req.IntervalDays > req.MaxIntervalDays || req.Name == "" || req.QueryMode == "" {
		return out, status.ErrBadRequest
	}
	in := &device.LocationEditPolicy{Access: admin.DeviceAccess(ctx), Id: id, Name: req.Name, Enabled: req.Enabled, QueryMode: req.QueryMode, IntervalDays: req.IntervalDays, MaxIntervalDays: req.MaxIntervalDays, MonthlyLimit: req.MonthlyLimit}
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.UpdateLocationPolicy(ctx, in)
	if err != nil {
		return out, err
	}
	if reply == nil || reply.Id != id {
		return out, status.ErrUnavailable
	}
	out = toLocationSaved(reply)
	return out, nil
}
