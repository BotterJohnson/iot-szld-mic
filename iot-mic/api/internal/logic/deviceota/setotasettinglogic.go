package deviceota

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
)

// SetOtaSetting 设置升级偏好。
func SetOtaSetting(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.OtaSetPreference) (types.OtaSaved, error) {
	var out types.OtaSaved
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	var fw *int64
	if req.FirmwareId != nil {
		val, err := request.ParseID(*req.FirmwareId)
		if err != nil {
			return out, err
		}
		fw = &val
	}
	middleware.MarkDispatch(ctx, "device")
	v, err := s.Device.SetOtaSetting(ctx, &device.OtaSetPreference{Access: access, Id: id, Mode: req.Mode, FirmwareId: fw})
	return saved(ctx, req.Id, v, err, v.GetChangedFields()...)
}
