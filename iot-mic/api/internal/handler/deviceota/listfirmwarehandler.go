package deviceota

import (
	"context"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/deviceota"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"net/http"
)

// ListFirmwareHandler 查询固件版本。
func ListFirmwareHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 仅转发当前动作获准的角色范围和已验证的操作者。
	return admin.Query(s, "firmware.read", []string{"keyword", "page", "pageSize"}, func(ctx context.Context, _ int64, req *types.OtaPage) (types.OtaFirmwares, error) {
		return deviceota.ListFirmware(ctx, s, admin.DeviceAccess(ctx), req)

	})
}
