package platformnotices

import (
	"context"
	"strconv"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
)

// ListPlatformInbox 读取本人消息。
func ListPlatformInbox(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.PlatformInboxQuery) (types.PlatformInboxList, error) {
	var out types.PlatformInboxList
	if req.Page < 1 || req.PageSize < 1 || req.PageSize > 100 {
		return out, status.ErrBadRequest
	}
	in := &platform.PlatformInboxQuery{ActorId: actor, Client: "web", UnreadOnly: req.UnreadOnly, Page: req.Page, PageSize: req.PageSize}
	middleware.MarkDispatch(ctx, "platform")
	data, err := s.Platform.ListPlatformInbox(ctx, in)
	if err != nil {
		return out, err
	}
	if data == nil || data.Total < int64(len(data.Items)) || len(data.Items) > int(req.PageSize) {
		return out, status.ErrUnavailable
	}
	out.Total = data.Total
	out.Unread = data.Unread
	out.Items = make([]types.PlatformInboxItem, 0, len(data.Items))
	for _, v := range data.Items {
		if v == nil {
			return types.PlatformInboxList{}, status.ErrUnavailable
		}
		out.Items = append(out.Items, types.PlatformInboxItem{Id: strconv.FormatInt(v.Id, 10), Title: v.Title, Content: v.Content, PublishedAtMs: v.PublishedAtMs, ExpiresAtMs: v.ExpiresAtMs, ReadAtMs: v.ReadAtMs})
	}
	return out, nil
}
