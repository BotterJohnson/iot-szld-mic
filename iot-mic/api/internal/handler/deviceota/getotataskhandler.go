package deviceota

import (
	"context"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/deviceota"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"net/http"
)

// GetOtaTaskHandler 查看传输进度和心跳证据。
func GetOtaTaskHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 仅转发当前动作获准的角色范围和已验证的操作者。
	return admin.Query(s, "ota.read", []string{"pendingOnly"}, func(ctx context.Context, _ int64, req *types.OtaTaskQuery) (types.OtaTaskView, error) {
		return deviceota.GetOtaTask(ctx, s, admin.DeviceAccess(ctx), req)

	})
}
