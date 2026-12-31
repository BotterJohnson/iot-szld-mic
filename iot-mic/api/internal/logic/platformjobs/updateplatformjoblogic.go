package platformjobs

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
)

// UpdatePlatformJob 修改停用任务。
func UpdatePlatformJob(ctx context.Context, s *svc.ServiceContext, actor int64, in *types.JobUpdate) (types.JobSaved, error) {
	var out types.JobSaved
	id, err := request.ParseID(in.Id)
	if err != nil {
		return out, err
	}

	if !validJobInput(in.Name, in.HandlerKey, in.CronExpr, in.TimeoutSeconds, in.MaxRetries, in.RetryDelaySeconds) {
		return out, status.ErrBadRequest
	}
	middleware.MarkDispatch(ctx, "platform")
	v, err := s.Platform.UpdatePlatformJob(ctx, &platform.JobUpdate{ActorId: actor, Id: &id, CanManageRetention: admin.Allows(ctx, "platform_retention.manage"), Name: in.Name, HandlerKey: in.HandlerKey, CronExpr: in.CronExpr, Timezone: in.Timezone, TimeoutSeconds: in.TimeoutSeconds, MaxRetries: in.MaxRetries, RetryDelaySeconds: in.RetryDelaySeconds, OverlapPolicy: in.OverlapPolicy})
	return jobSaved(ctx, in.Id, v, err)
}
