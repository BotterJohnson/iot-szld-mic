package deviceota

import (
	"context"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/deviceota"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"net/http"
)

// UploadFaultImageHandler 上传私有故障图片。
func UploadFaultImageHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 仅转发当前动作获准的角色范围和已验证的操作者。
	return admin.JSONLimit(s, "device_fault.report", "device", 4<<20, func(ctx context.Context, _ int64, req *types.OtaImageUpload) (types.OtaStoredFile, error) {
		out, err := deviceota.UploadFaultImage(ctx, s, admin.DeviceAccess(ctx), req)
		if err == nil {
			admin.Target(ctx, out.Id)
		}
		return out, err
	})
}
