package deviceota

import (
	"context"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/deviceota"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"net/http"
)

// UploadFirmwareHandler 上传私有固件文件。
func UploadFirmwareHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 仅转发当前动作获准的角色范围和已验证的操作者。
	return admin.JSONLimit(s, "firmware.write", "firmware_file", 4<<20, func(ctx context.Context, _ int64, req *types.OtaUpload) (types.OtaStoredFile, error) {
		out, err := deviceota.UploadFirmware(ctx, s, admin.DeviceAccess(ctx), req)
		if err == nil {
			admin.Target(ctx, out.Id)
		}
		return out, err
	})
}
