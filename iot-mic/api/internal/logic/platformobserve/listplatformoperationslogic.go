package platformobserve

import (
	"context"
	"strconv"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
)

// ListPlatformOperations 检索操作审计。
func ListPlatformOperations(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.PlatformOperationQuery) (types.PlatformOperationList, error) {
	var out types.PlatformOperationList
	if !validQuery(req.Page, req.PageSize, req.Client, req.Result, req.RequestId, req.FromMs, req.UntilMs) {
		return out, status.ErrBadRequest
	}
	user, err := auditID(req.UserId)
	if err != nil {
		return out, err
	}
	device, err := auditID(req.DeviceId)
	if err != nil || req.Action != "" && !actionPattern.MatchString(req.Action) {
		return out, status.ErrBadRequest
	}
	in := &platform.PlatformOperationQuery{ActorId: actor, Client: req.Client, Page: req.Page, PageSize: req.PageSize, UserId: user, RequestId: req.RequestId, Result: req.Result, FromMs: req.FromMs, UntilMs: req.UntilMs, DeviceId: device, Action: req.Action}
	middleware.MarkDispatch(ctx, "platform")
	data, err := s.Platform.ListPlatformOperations(ctx, in)
	if err != nil {
		return out, err
	}
	if data == nil || data.Total < int64(len(data.Items)) || len(data.Items) > int(req.PageSize) {
		return out, status.ErrUnavailable
	}
	out.Total = data.Total
	out.Items = make([]types.PlatformOperationItem, 0, len(data.Items))
	for _, row := range data.Items {
		if row == nil {
			return types.PlatformOperationList{}, status.ErrUnavailable
		}
		item := types.PlatformOperationItem{Id: strconv.FormatInt(row.Id, 10), Client: row.Client, RequestId: row.RequestId, Result: row.Result, OccurredAtMs: row.OccurredAtMs, ExpiresAtMs: row.ExpiresAtMs, UserId: strconv.FormatInt(row.UserId, 10), Action: row.Action, Summary: row.Summary, ResourceType: row.ResourceType, ResourceId: auditString(row.ResourceId), DeviceId: auditString(row.DeviceId)}

		out.Items = append(out.Items, item)
	}
	return out, nil
}
