package rhythmdrafts

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/rhythm"
)

// RemoveRhythmMode 移除律动模式。
func RemoveRhythmMode(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.RhythmModeTarget) (types.RhythmDraftResult, error) {
	var out types.RhythmDraftResult
	in := &rhythm.RhythmModeTarget{ActorId: actor}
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
	middleware.MarkDispatch(ctx, "rhythm")
	v, err := s.Rhythm.RemoveRhythmMode(ctx, in)
	return draftResult(ctx, req.Id, v, err)
}
