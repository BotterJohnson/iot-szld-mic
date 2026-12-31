package platformobserve

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/platformobserve"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// ListPlatformLoginsHandler 检索登录审计。
func ListPlatformLoginsHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 按路由动作核验当前会话，操作主体只取自授权结果。
	return admin.Query(s, "platform_login.read", []string{"page", "pageSize", "client", "result", "requestId", "userId", "fromMs", "untilMs"}, func(ctx context.Context, actor int64, req *types.PlatformLoginQuery) (types.PlatformLoginList, error) {
		return platformobserve.ListPlatformLogins(ctx, s, actor, req)

	})
}
