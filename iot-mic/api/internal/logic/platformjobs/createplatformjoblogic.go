package platformjobs

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
)

// CreatePlatformJob 新增停用任务。
func CreatePlatformJob(ctx context.Context, s *svc.ServiceContext, actor int64, in *types.JobCreate) (types.JobSaved, error) {
	var out types.JobSaved

	if in.Code == "" || !validJobInput(in.Name, in.HandlerKey, in.CronExpr, in.TimeoutSeconds, in.MaxRetries, in.RetryDelaySeconds) {
		return out, status.ErrBadRequest
	}
	middleware.MarkDispatch(ctx, "platform")
	v, err := s.Platform.CreatePlatformJob(ctx, &platform.JobCreate{ActorId: actor, CanManageRetention: admin.Allows(ctx, "platform_retention.manage"), Code: in.Code, Name: in.Name, HandlerKey: in.HandlerKey, CronExpr: in.CronExpr, Timezone: in.Timezone, TimeoutSeconds: in.TimeoutSeconds, MaxRetries: in.MaxRetries, RetryDelaySeconds: in.RetryDelaySeconds, OverlapPolicy: in.OverlapPolicy})
	return jobSaved(ctx, "", v, err)
}
