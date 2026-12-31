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

// CreateLocationPolicy 新建定位策略，按独立的设备 RPC 契约转换参数和结果。
func CreateLocationPolicy(ctx context.Context, s *svc.ServiceContext, req *types.LocationNewPolicy) (types.LocationSaved, error) {
	var out types.LocationSaved
	if req.Enabled == nil || req.MonthlyLimit == nil || *req.MonthlyLimit < 0 || req.IntervalDays <= 0 || req.IntervalDays > req.MaxIntervalDays || req.Name == "" || req.QueryMode == "" {
		return out, status.ErrBadRequest
	}
	in := &device.LocationNewPolicy{Access: admin.DeviceAccess(ctx), Name: req.Name, Enabled: req.Enabled, QueryMode: req.QueryMode, IntervalDays: req.IntervalDays, MaxIntervalDays: req.MaxIntervalDays, MonthlyLimit: req.MonthlyLimit}
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.CreateLocationPolicy(ctx, in)
	if err != nil {
		return out, err
	}
	if reply == nil {
		return out, status.ErrUnavailable
	}
	out = toLocationSaved(reply)
	admin.Target(ctx, out.Id)
	return out, nil
}
