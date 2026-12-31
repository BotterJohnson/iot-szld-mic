package rhythmdrafts

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/rhythm"
)

// SetRhythmFit 设置模式适配条件。
func SetRhythmFit(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.RhythmFitInput) (types.RhythmDraftResult, error) {
	var out types.RhythmDraftResult
	in := &rhythm.RhythmFitInput{ActorId: actor}
	rawId, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	in.Id = &rawId
	rawModeId, err := request.ParseID(req.ModeId)
	if err != nil {
		return out, err
	}
	in.ModeId = &rawModeId
	if req.ModelIds == nil {
		return out, status.ErrBadRequest
	}
	for _, raw := range req.ModelIds {
		parsed, err := request.ParseID(raw)
		if err != nil {
			return out, err
		}
		in.ModelIds = append(in.ModelIds, parsed)
	}
	if req.Capabilities == nil {
		return out, status.ErrBadRequest
	}
	in.Capabilities = req.Capabilities
	middleware.MarkDispatch(ctx, "rhythm")
	v, err := s.Rhythm.SetRhythmFit(ctx, in)
	return draftResult(ctx, req.Id, v, err)
}
