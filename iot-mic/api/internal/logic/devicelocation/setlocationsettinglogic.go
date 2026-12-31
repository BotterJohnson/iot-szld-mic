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

// SetLocationSetting 设置单机自动定位，按独立的设备 RPC 契约转换参数和结果。
func SetLocationSetting(ctx context.Context, s *svc.ServiceContext, req *types.LocationSet) (types.LocationSaved, error) {
	var out types.LocationSaved
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	policyId, err := request.ParseID(req.PolicyId)
	if err != nil {
		return out, err
	}
	if req.Enabled == nil || !*req.Enabled && req.NextAt != nil {
		return out, status.ErrBadRequest
	}
	in := &device.LocationSet{Access: admin.DeviceAccess(ctx), Id: id, PolicyId: policyId, Enabled: req.Enabled, NextAt: req.NextAt}
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.SetLocationSetting(ctx, in)
	if err != nil {
		return out, err
	}
	if reply == nil || reply.Id != id {
		return out, status.ErrUnavailable
	}
	out = toLocationSaved(reply)
	return out, nil
}
