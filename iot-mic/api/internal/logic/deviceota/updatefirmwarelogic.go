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

// UpdateFirmware 维护固件及启用状态。
func UpdateFirmware(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.OtaEditFirmware) (types.OtaSaved, error) {
	var out types.OtaSaved
	id, err := request.ParseID(req.Id)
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
	v, err := s.Device.UpdateFirmware(ctx, &device.OtaEditFirmware{Access: access, Id: id, FileId: file, ReleaseNotes: req.ReleaseNotes, Enabled: req.Enabled})
	return saved(ctx, req.Id, v, err, v.GetChangedFields()...)
}
