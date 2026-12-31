package deviceota

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
)

// ReleaseOtaBatch 放行或继续灰度批次。
func ReleaseOtaBatch(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.OtaTargetAction) (types.OtaSaved, error) {
	var out types.OtaSaved
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	middleware.MarkDispatch(ctx, "device")
	v, err := s.Device.ReleaseOtaBatch(ctx, &device.OtaTargetAction{Access: access, Id: id})
	return saved(ctx, req.Id, v, err, "status", "approved_by", "approved_at")
}
