package platformjobs

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
)

// PreviewPlatformRetention 预览日志保留范围。
func PreviewPlatformRetention(ctx context.Context, s *svc.ServiceContext, actor int64, in *types.RetentionQuery) (types.RetentionCounts, error) {
	var out types.RetentionCounts

	if !jobLogKind(in.Kind) || in.Days < 1 || in.Days > 36500 {
		return out, status.ErrBadRequest
	}
	middleware.MarkDispatch(ctx, "platform")
	v, err := s.Platform.PreviewPlatformRetention(ctx, &platform.RetentionQuery{ActorId: actor, Kind: in.Kind, Days: in.Days})
	if err != nil {
		return out, err
	}
	if v == nil {
		return out, status.ErrUnavailable
	}
	return types.RetentionCounts{Unset: v.Unset, WouldExpire: v.WouldExpire, Expired: v.Expired}, nil
}
