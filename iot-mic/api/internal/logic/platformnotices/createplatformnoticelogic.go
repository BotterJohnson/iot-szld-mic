package platformnotices

import (
	"context"
	"strconv"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
)

// CreatePlatformNotice 创建公告草稿。
func CreatePlatformNotice(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.PlatformNoticeCreate) (types.PlatformNoticeSaved, error) {
	var out types.PlatformNoticeSaved

	in := &platform.PlatformNoticeCreate{ActorId: actor, Title: req.Title, Content: req.Content, Audience: req.Audience}
	middleware.MarkDispatch(ctx, "platform")
	data, err := s.Platform.CreatePlatformNotice(ctx, in)
	if err != nil {
		return out, err
	}
	if data == nil || data.Id <= 0 || data.Status != "draft" {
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
