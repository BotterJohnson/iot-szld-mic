package deviceota

import (
	"context"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/deviceota"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"net/http"
)

// GetFaultImageHandler 查看已绑定的故障图片。
func GetFaultImageHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 仅转发当前动作获准的角色范围和已验证的操作者。
	return admin.Query(s, "device_fault.read", []string{}, func(ctx context.Context, _ int64, req *types.OtaImageQuery) (types.OtaImageData, error) {
		return deviceota.GetFaultImage(ctx, s, admin.DeviceAccess(ctx), req)

	})
}
