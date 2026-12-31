package platformobserve

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/platformobserve"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// ListPlatformOperationsHandler 检索操作审计。
func ListPlatformOperationsHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 按路由动作核验当前会话，操作主体只取自授权结果。
	return admin.Query(s, "platform_operation.read", []string{"page", "pageSize", "client", "result", "requestId", "userId", "fromMs", "untilMs", "deviceId", "action"}, func(ctx context.Context, actor int64, req *types.PlatformOperationQuery) (types.PlatformOperationList, error) {
		return platformobserve.ListPlatformOperations(ctx, s, actor, req)

	})
}
