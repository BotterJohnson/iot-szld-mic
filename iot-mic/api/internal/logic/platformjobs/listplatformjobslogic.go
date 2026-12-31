package platformjobs

import (
	"context"
	"strconv"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
)

// ListPlatformJobs 分页查看任务和可选处理器。
func ListPlatformJobs(ctx context.Context, s *svc.ServiceContext, actor int64, in *types.JobPage) (types.JobList, error) {
	var out types.JobList

	if in.Page < 1 || in.PageSize < 1 || in.PageSize > 100 {
		return out, status.ErrBadRequest
	}
	middleware.MarkDispatch(ctx, "platform")
	v, err := s.Platform.ListPlatformJobs(ctx, &platform.JobPage{ActorId: actor, Page: in.Page, PageSize: in.PageSize, Enabled: in.Enabled, Keyword: in.Keyword})
	if err != nil {
		return out, err
	}
	if v == nil {
		return out, status.ErrUnavailable
	}
	out.Items = make([]types.JobView, 0, len(v.Items))
	out.Total = v.Total
	out.Handlers = v.Handlers
	for _, j := range v.Items {
		if j == nil {
			return types.JobList{}, status.ErrUnavailable
		}
		out.Items = append(out.Items, types.JobView{Id: strconv.FormatInt(j.Id, 10), Code: j.Code, Name: j.Name, HandlerKey: j.HandlerKey, CronExpr: j.CronExpr, Timezone: j.Timezone, Enabled: j.Enabled, TimeoutSeconds: j.TimeoutSeconds, MaxRetries: j.MaxRetries, RetryDelaySeconds: j.RetryDelaySeconds, OverlapPolicy: j.OverlapPolicy, NextRunAt: j.NextRunAt})
	}
	return out, nil
}
