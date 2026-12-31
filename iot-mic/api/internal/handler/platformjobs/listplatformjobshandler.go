package platformjobs

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/platformjobs"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// ListPlatformJobsHandler 分页查看任务和可选处理器。
func ListPlatformJobsHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 只允许服务端核验的主体及本次动作，客户端不能覆盖权限。
	return admin.Query(s, "platform_job.read", []string{"keyword", "enabled", "page", "pageSize"}, func(ctx context.Context, actor int64, in *types.JobPage) (types.JobList, error) {
		return platformjobs.ListPlatformJobs(ctx, s, actor, in)

	})
}
