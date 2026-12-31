package platformjobs

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
)

// ApplyPlatformRetention 为一批未设期限记录设置保留天数。
func ApplyPlatformRetention(ctx context.Context, s *svc.ServiceContext, actor int64, in *types.RetentionApply) (types.RetentionBatch, error) {
	var out types.RetentionBatch

	if !jobLogKind(in.Kind) || in.Days < 1 || in.Days > 36500 || !in.Confirmed || in.Limit < 1 || in.Limit > 1000 {
		return out, status.ErrBadRequest
	}
	middleware.MarkDispatch(ctx, "platform")
	v, err := s.Platform.ApplyPlatformRetention(ctx, &platform.RetentionApply{ActorId: actor, Kind: in.Kind, Days: in.Days, Confirmed: in.Confirmed, Limit: in.Limit})
	return retentionBatch(ctx, v, err, "expires_at", in.Limit)
}
