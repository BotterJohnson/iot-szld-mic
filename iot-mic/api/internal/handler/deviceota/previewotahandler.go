package deviceota

import (
	"context"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/deviceota"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"net/http"
)

// PreviewOtaHandler 预览升级目标并保存待放行批次。
func PreviewOtaHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 仅转发当前动作获准的角色范围和已验证的操作者。
	return admin.JSON(s, "firmware.upgrade", "ota_task", func(ctx context.Context, _ int64, req *types.OtaPreview) (types.OtaTaskView, error) {
		out, err := deviceota.PreviewOta(ctx, s, admin.DeviceAccess(ctx), req)
		if err == nil {
			admin.Target(ctx, out.Id)
		}
		return out, err
	})
}
