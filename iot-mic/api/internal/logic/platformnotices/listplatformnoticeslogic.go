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

// ListPlatformNotices 查询公告管理列表。
func ListPlatformNotices(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.PlatformNoticeQuery) (types.PlatformNoticeList, error) {
	var out types.PlatformNoticeList
	if req.Page < 1 || req.PageSize < 1 || req.PageSize > 100 {
		return out, status.ErrBadRequest
	}
	in := &platform.PlatformNoticeQuery{ActorId: actor, Audience: req.Audience, Status: req.Status, Keyword: req.Keyword, Page: req.Page, PageSize: req.PageSize}
	middleware.MarkDispatch(ctx, "platform")
	data, err := s.Platform.ListPlatformNotices(ctx, in)
	if err != nil {
		return out, err
	}
	if data == nil || data.Total < int64(len(data.Items)) || len(data.Items) > int(req.PageSize) {
		return out, status.ErrUnavailable
	}
	out.Total = data.Total

	out.Items = make([]types.PlatformNotice, 0, len(data.Items))
	for _, v := range data.Items {
		if v == nil {
			return types.PlatformNoticeList{}, status.ErrUnavailable
		}
		out.Items = append(out.Items, types.PlatformNotice{Id: strconv.FormatInt(v.Id, 10), Title: v.Title, Content: v.Content, PublishedAtMs: v.PublishedAtMs, ExpiresAtMs: v.ExpiresAtMs, ReadCount: v.ReadCount, Audience: v.Audience, Status: v.Status})
	}
	return out, nil
}
