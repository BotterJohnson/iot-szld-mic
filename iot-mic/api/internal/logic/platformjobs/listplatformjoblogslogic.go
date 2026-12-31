package platformjobs

import (
	"context"
	"strconv"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
)

// ListPlatformJobLogs 查看执行尝试与重试结果。
func ListPlatformJobLogs(ctx context.Context, s *svc.ServiceContext, actor int64, in *types.JobLogPage) (types.JobLogList, error) {
	var out types.JobLogList

	var id *int64
	if in.JobId != "" {
		n, err := request.ParseID(in.JobId)
		if err != nil {
			return out, err
		}
		id = &n
	}
	if in.Page < 1 || in.PageSize < 1 || in.PageSize > 100 {
		return out, status.ErrBadRequest
	}
	middleware.MarkDispatch(ctx, "platform")
	v, err := s.Platform.ListPlatformJobLogs(ctx, &platform.JobLogPage{ActorId: actor, Page: in.Page, PageSize: in.PageSize, Status: in.Status, RunKey: in.RunKey, JobId: id})
	if err != nil {
		return out, err
	}
	if v == nil {
		return out, status.ErrUnavailable
	}
	out.Items = make([]types.JobLogView, 0, len(v.Items))
	out.Total = v.Total
	for _, j := range v.Items {
		if j == nil {
			return types.JobLogList{}, status.ErrUnavailable
		}
		out.Items = append(out.Items, types.JobLogView{Id: strconv.FormatInt(j.Id, 10), JobId: strconv.FormatInt(j.JobId, 10), RunKey: j.RunKey, Attempt: j.Attempt, TriggerType: j.TriggerType, Status: j.Status, ScheduledAt: j.ScheduledAt, StartedAt: j.StartedAt, FinishedAt: j.FinishedAt, ExpiresAt: j.ExpiresAt, Summary: j.Summary})
	}
	return out, nil
}
