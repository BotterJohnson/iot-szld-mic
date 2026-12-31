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

// CreateFirmware 登记已验证的固件。
func CreateFirmware(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.OtaNewFirmware) (types.OtaSaved, error) {
	var out types.OtaSaved
	hw, err := request.ParseID(req.HardwareId)
	if err != nil {
		return out, err
	}
	file, err := request.ParseID(req.FileId)
	if err != nil {
		return out, err
	}
	if req.Enabled == nil {
		return out, status.ErrBadRequest
	}
	middleware.MarkDispatch(ctx, "device")
	v, err := s.Device.CreateFirmware(ctx, &device.OtaNewFirmware{Access: access, HardwareId: hw, Version: req.Version, FileId: file, ReleaseNotes: req.ReleaseNotes, Enabled: req.Enabled})
	return saved(ctx, "", v, err, "hardware_id", "version", "file_id", "release_notes", "enabled")
}
