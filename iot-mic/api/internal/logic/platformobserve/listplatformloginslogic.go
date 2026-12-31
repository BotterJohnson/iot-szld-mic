package platformobserve

import (
	"context"
	"strconv"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
)

// ListPlatformLogins 检索登录审计。
func ListPlatformLogins(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.PlatformLoginQuery) (types.PlatformLoginList, error) {
	var out types.PlatformLoginList
	if !validQuery(req.Page, req.PageSize, req.Client, req.Result, req.RequestId, req.FromMs, req.UntilMs) {
		return out, status.ErrBadRequest
	}
	user, err := auditID(req.UserId)
	if err != nil {
		return out, err
	}
	source := admin.Allows(ctx, "login_log.view") && admin.Allows(ctx, "login_log.source")
	in := &platform.PlatformLoginQuery{ActorId: actor, Client: req.Client, Page: req.Page, PageSize: req.PageSize, UserId: user, RequestId: req.RequestId, Result: req.Result, FromMs: req.FromMs, UntilMs: req.UntilMs, IncludeSource: source}
	middleware.MarkDispatch(ctx, "platform")
	data, err := s.Platform.ListPlatformLogins(ctx, in)
	if err != nil {
		return out, err
	}
	if data == nil || data.Total < int64(len(data.Items)) || len(data.Items) > int(req.PageSize) {
		return out, status.ErrUnavailable
	}
	out.Total = data.Total
	out.Items = make([]types.PlatformLoginItem, 0, len(data.Items))
	for _, row := range data.Items {
		if row == nil {
			return types.PlatformLoginList{}, status.ErrUnavailable
		}
		item := types.PlatformLoginItem{Id: strconv.FormatInt(row.Id, 10), Client: row.Client, RequestId: row.RequestId, Result: row.Result, OccurredAtMs: row.OccurredAtMs, ExpiresAtMs: row.ExpiresAtMs, UserId: auditString(row.UserId)}
		if source {
			item.SourceNetwork = row.SourceNetwork
		}
		out.Items = append(out.Items, item)
	}
	return out, nil
}
