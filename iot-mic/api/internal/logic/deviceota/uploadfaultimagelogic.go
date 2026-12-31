package deviceota

import (
	"context"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
	"slices"
)

// UploadFaultImage 上传私有故障图片。
func UploadFaultImage(ctx context.Context, s *svc.ServiceContext, access *device.DeviceAccess, req *types.OtaImageUpload) (types.OtaStoredFile, error) {
	var out types.OtaStoredFile
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	for _, role := range access.Scopes {
		if role.GetAll() || slices.Contains(role.GetDeviceIds(), id) {
			return upload(ctx, s, access.ActorId, "fault", req.Name, req.ContentBase64, "")
		}
	}
	return out, status.ErrNotFound
}
