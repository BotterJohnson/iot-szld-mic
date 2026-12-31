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

// DecideLocationReview 确认迁移或位置未变，按独立的设备 RPC 契约转换参数和结果。
func DecideLocationReview(ctx context.Context, s *svc.ServiceContext, req *types.LocationDecision) (types.LocationSaved, error) {
	var out types.LocationSaved
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	if req.Status != "moved" && req.Status != "unchanged" {
		return out, status.ErrBadRequest
	}
	in := &device.LocationDecision{Access: admin.DeviceAccess(ctx), Id: id, Status: req.Status, Note: req.Note}
	middleware.MarkDispatch(ctx, "device")
	reply, err := s.Device.DecideLocationReview(ctx, in)
	if err != nil {
		return out, err
	}
	if reply == nil || reply.Id != id {
		return out, status.ErrUnavailable
	}
	out = toLocationSaved(reply)
	return out, nil
}
