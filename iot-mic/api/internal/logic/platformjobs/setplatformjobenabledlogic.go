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

// SetPlatformJobEnabled 设置自动调度状态。
func SetPlatformJobEnabled(ctx context.Context, s *svc.ServiceContext, actor int64, in *types.JobSwitch) (types.JobSaved, error) {
	var out types.JobSaved
	id, err := request.ParseID(in.Id)
	if err != nil {
		return out, err
	}

	if in.Enabled == nil {
		return out, status.ErrBadRequest
	}
	middleware.MarkDispatch(ctx, "platform")
	v, err := s.Platform.SetPlatformJobEnabled(ctx, &platform.JobSwitch{ActorId: actor, Id: &id, CanManageRetention: admin.Allows(ctx, "platform_retention.manage"), Enabled: in.Enabled})
	return jobSaved(ctx, in.Id, v, err)
}
