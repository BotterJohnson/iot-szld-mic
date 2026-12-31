package platformjobs

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/platformjobs"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// SetPlatformJobEnabledHandler 设置自动调度状态。
func SetPlatformJobEnabledHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 只允许服务端核验的主体及本次动作，客户端不能覆盖权限。
	return admin.JSON(s, "platform_job.write", "platform_job", func(ctx context.Context, actor int64, in *types.JobSwitch) (types.JobSaved, error) {
		return platformjobs.SetPlatformJobEnabled(ctx, s, actor, in)

	})
}
