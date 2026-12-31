package platformnotices

import (
	"context"
	"strconv"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
)

// WithdrawPlatformNotice 撤回公告。
func WithdrawPlatformNotice(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.PlatformNoticeTarget) (types.PlatformNoticeSaved, error) {
	var out types.PlatformNoticeSaved
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	in := &platform.PlatformNoticeTarget{ActorId: actor, Id: &id}
	middleware.MarkDispatch(ctx, "platform")
	data, err := s.Platform.WithdrawPlatformNotice(ctx, in)
	if err != nil {
		return out, err
	}
	if data == nil || data.Id != id || data.Status != "withdrawn" {
		return out, status.ErrUnavailable
	}
	for _, field := range data.ChangedFields {
		switch field {
		case "title", "content", "audience", "status", "published_at", "expires_at":
		default:
			return out, status.ErrUnavailable
		}
	}
	middleware.MarkAdminChange(ctx, &identity.AdminChange{ChangedFields: data.ChangedFields})
	return types.PlatformNoticeSaved{Id: strconv.FormatInt(data.Id, 10), Status: data.Status}, nil
}
