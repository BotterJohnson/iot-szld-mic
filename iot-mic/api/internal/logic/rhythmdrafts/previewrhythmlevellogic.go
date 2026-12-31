package rhythmdrafts

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/rhythm"
)

// PreviewRhythmLevel 预检档位分段。
func PreviewRhythmLevel(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.RhythmLevelPreview) (types.RhythmLevelCheck, error) {
	var out types.RhythmLevelCheck
	in := &rhythm.RhythmLevelPreview{ActorId: actor}
	in.StaticRate = req.StaticRate
	in.Segments = segments(req.Segments)
	middleware.MarkDispatch(ctx, "rhythm")
	v, err := s.Rhythm.PreviewRhythmLevel(ctx, in)

	if err != nil {
		return out, err
	}
	if v == nil {
		return out, status.ErrUnavailable
	}
	out.Valid = v.Valid
	out.TotalMinutes = v.TotalMinutes
	out.Issues = make([]types.RhythmSegmentIssue, 0, len(v.Issues))
	for _, issue := range v.Issues {
		if issue == nil {
			return out, status.ErrUnavailable
		}
		out.Issues = append(out.Issues, types.RhythmSegmentIssue{Index: issue.Index, Field: issue.Field, Reason: issue.Reason})
	}
	return out, nil
}
