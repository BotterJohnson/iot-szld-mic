package platformjobs

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/platformjobs"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// ListPlatformJobLogsHandler 查看执行尝试与重试结果。
func ListPlatformJobLogsHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 只允许服务端核验的主体及本次动作，客户端不能覆盖权限。
	return admin.Query(s, "platform_job_log.read", []string{"page", "pageSize", "jobId", "status", "runKey"}, func(ctx context.Context, actor int64, in *types.JobLogPage) (types.JobLogList, error) {
		return platformjobs.ListPlatformJobLogs(ctx, s, actor, in)

	})
}
