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

// UpdatePlatformNotice 修改公告草稿。
func UpdatePlatformNotice(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.PlatformNoticeEdit) (types.PlatformNoticeSaved, error) {
	var out types.PlatformNoticeSaved
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	in := &platform.PlatformNoticeEdit{ActorId: actor, Id: &id, Title: req.Title, Content: req.Content, Audience: req.Audience}
	middleware.MarkDispatch(ctx, "platform")
	data, err := s.Platform.UpdatePlatformNotice(ctx, in)
	if err != nil {
		return out, err
	}
	if data == nil || data.Id != id || data.Status != "draft" {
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
