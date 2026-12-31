package rhythmdrafts

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/rhythm"
)

// CreateRhythmDraft 新建律动草稿。
func CreateRhythmDraft(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.RhythmDraftCreate) (types.RhythmDraftResult, error) {
	var out types.RhythmDraftResult
	in := &rhythm.RhythmDraftCreate{ActorId: actor}
	in.Version = req.Version
	in.Name = req.Name
	if req.SourceId != nil {
		rawSourceId, err := request.ParseID(*req.SourceId)
		if err != nil {
			return out, err
		}
		in.SourceId = &rawSourceId
	}
	middleware.MarkDispatch(ctx, "rhythm")
	v, err := s.Rhythm.CreateRhythmDraft(ctx, in)
	return draftResult(ctx, "", v, err)
}
