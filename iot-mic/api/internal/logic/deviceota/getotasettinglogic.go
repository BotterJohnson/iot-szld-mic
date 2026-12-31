package deviceota

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
)

// GetOtaSetting 读取升级偏好。
func GetOtaSetting(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.OtaDevice) (types.OtaPreference, error) {
	var out types.OtaPreference
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	middleware.MarkDispatch(ctx, "device")
	v, err := s.Device.GetOtaSetting(ctx, &device.OtaDevice{Access: access, Id: id})
	if err != nil {
		return out, err
	}
	if v == nil {
		return out, status.ErrUnavailable
	}
	return types.OtaPreference{Mode: v.Mode, FirmwareId: optional(v.FirmwareId)}, nil
}
