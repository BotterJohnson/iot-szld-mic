package platformjobs

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
)

// PurgePlatformLogs 分批清理已到期日志。
func PurgePlatformLogs(ctx context.Context, s *svc.ServiceContext, actor int64, in *types.RetentionPurge) (types.RetentionBatch, error) {
	var out types.RetentionBatch

	if !jobLogKind(in.Kind) || !in.Confirmed || in.Limit < 1 || in.Limit > 1000 {
		return out, status.ErrBadRequest
	}
	middleware.MarkDispatch(ctx, "platform")
	v, err := s.Platform.PurgePlatformLogs(ctx, &platform.RetentionPurge{ActorId: actor, Kind: in.Kind, Confirmed: in.Confirmed, Limit: in.Limit})
	return retentionBatch(ctx, v, err, "deleted_logs", in.Limit)
}
