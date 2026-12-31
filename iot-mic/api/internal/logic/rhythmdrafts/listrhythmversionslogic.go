package rhythmdrafts

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/rhythm"
)

// ListRhythmVersions 分页查看律动版本。
func ListRhythmVersions(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.RhythmVersionQuery) (types.RhythmVersionList, error) {
	var out types.RhythmVersionList
	in := &rhythm.RhythmVersionQuery{ActorId: actor}
	in.Keyword = req.Keyword
	in.Status = req.Status
	in.Page = req.Page
	in.PageSize = req.PageSize
	middleware.MarkDispatch(ctx, "rhythm")
	v, err := s.Rhythm.ListRhythmVersions(ctx, in)

	if err != nil {
		return out, err
	}
	if v == nil {
		return out, status.ErrUnavailable
	}
	out.Total = v.Total
	out.Items = make([]types.RhythmVersionSummary, 0, len(v.Items))
	for _, x := range v.Items {
		if x == nil {
			return out, status.ErrUnavailable
		}
		out.Items = append(out.Items, VersionSummary(x))
	}
	return out, nil
}
