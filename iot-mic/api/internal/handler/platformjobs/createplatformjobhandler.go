package platformjobs

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/platformjobs"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// CreatePlatformJobHandler 新增停用任务。
func CreatePlatformJobHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 只允许服务端核验的主体及本次动作，客户端不能覆盖权限。
	return admin.JSON(s, "platform_job.write", "platform_job", func(ctx context.Context, actor int64, in *types.JobCreate) (types.JobSaved, error) {
		result, err := platformjobs.CreatePlatformJob(ctx, s, actor, in)
		if err == nil {
			admin.Target(ctx, result.Id)
		}
		return result, err
	})
}
