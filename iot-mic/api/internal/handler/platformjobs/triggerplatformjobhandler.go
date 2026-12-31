package platformjobs

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/platformjobs"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// TriggerPlatformJobHandler 手动触发任务。
func TriggerPlatformJobHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 只允许服务端核验的主体及本次动作，客户端不能覆盖权限。
	return admin.JSON(s, "platform_job.run", "platform_job", func(ctx context.Context, actor int64, in *types.JobTrigger) (types.JobTriggered, error) {
		return platformjobs.TriggerPlatformJob(ctx, s, actor, in)

	})
}
