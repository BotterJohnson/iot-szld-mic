package deviceota

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
)

// UploadFirmware 上传私有固件文件。
func UploadFirmware(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.OtaUpload) (types.OtaStoredFile, error) {
	var out types.OtaStoredFile
	if len(req.Sha256) != 64 {
		return out, status.ErrBadRequest
	}
	return upload(ctx, s, access.ActorId, "firmware", req.Name, req.ContentBase64, req.Sha256)
}
