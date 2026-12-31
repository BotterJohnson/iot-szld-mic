package platformjobs

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/platformjobs"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// PreviewPlatformRetentionHandler 预览日志保留范围。
func PreviewPlatformRetentionHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 只允许服务端核验的主体及本次动作，客户端不能覆盖权限。
	return admin.Query(s, "platform_retention.manage", []string{"kind", "days"}, func(ctx context.Context, actor int64, in *types.RetentionQuery) (types.RetentionCounts, error) {
		return platformjobs.PreviewPlatformRetention(ctx, s, actor, in)

	})
}
