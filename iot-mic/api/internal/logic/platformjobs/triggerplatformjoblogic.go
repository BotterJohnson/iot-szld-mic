package platformjobs

import (
	"context"
	"strconv"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
)

// TriggerPlatformJob 手动触发任务。
func TriggerPlatformJob(ctx context.Context, s *svc.ServiceContext, actor int64, in *types.JobTrigger) (types.JobTriggered, error) {
	var out types.JobTriggered
	id, err := request.ParseID(in.Id)
	if err != nil {
		return out, err
	}

	if !manualRequest.MatchString(in.RequestId) {
		return out, status.ErrBadRequest
	}
	middleware.MarkDispatch(ctx, "platform")
	v, err := s.Platform.TriggerPlatformJob(ctx, &platform.JobTrigger{ActorId: actor, Id: &id, CanManageRetention: admin.Allows(ctx, "platform_retention.manage"), RequestId: in.RequestId})
	if err != nil {
		return out, err
	}
	if v == nil || v.RunKey == "" {
		return out, status.ErrUnavailable
	}
	switch v.Status {
	case "queued", "running", "success", "skipped", "failed", "timeout":
	default:
		return out, status.ErrUnavailable
	}
	if v.Created {
		middleware.MarkAdminChange(ctx, &identity.AdminChange{ChangedFields: []string{"job_log"}})
	}
	return types.JobTriggered{Id: strconv.FormatInt(v.Id, 10), RunKey: v.RunKey, Status: v.Status, Created: v.Created}, nil
}
