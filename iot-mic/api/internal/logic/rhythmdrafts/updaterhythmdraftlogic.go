package rhythmdrafts

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/rhythm"
)

// UpdateRhythmDraft 编辑律动草稿。
func UpdateRhythmDraft(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.RhythmDraftUpdate) (types.RhythmDraftResult, error) {
	var out types.RhythmDraftResult
	in := &rhythm.RhythmDraftUpdate{ActorId: actor}
	rawId, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	in.Id = &rawId
	in.Version = req.Version
	in.Name = req.Name
	middleware.MarkDispatch(ctx, "rhythm")
	v, err := s.Rhythm.UpdateRhythmDraft(ctx, in)
	return draftResult(ctx, req.Id, v, err)
}
