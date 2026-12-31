package platformjobs

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/platformjobs"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// PurgePlatformLogsHandler 分批清理已到期日志。
func PurgePlatformLogsHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 只允许服务端核验的主体及本次动作，客户端不能覆盖权限。
	return admin.JSON(s, "platform_retention.manage", "platform_retention", func(ctx context.Context, actor int64, in *types.RetentionPurge) (types.RetentionBatch, error) {
		return platformjobs.PurgePlatformLogs(ctx, s, actor, in)

	})
}
