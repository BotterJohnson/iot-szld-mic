package platformobserve

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/platformobserve"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// GetPlatformServicesHandler 查看服务采集状态。
func GetPlatformServicesHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 按路由动作核验当前会话，操作主体只取自授权结果。
	return admin.Query(s, "platform_monitor.read", nil, func(ctx context.Context, actor int64, req *struct{}) (types.PlatformServiceList, error) {
		return platformobserve.GetPlatformServices(ctx, s, actor)

	})
}
