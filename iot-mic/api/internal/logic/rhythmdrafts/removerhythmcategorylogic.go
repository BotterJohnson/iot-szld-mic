package rhythmdrafts

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/rhythm"
)

// RemoveRhythmCategory 移出律动分类。
func RemoveRhythmCategory(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.RhythmCategoryTarget) (types.RhythmDraftResult, error) {
	var out types.RhythmDraftResult
	in := &rhythm.RhythmCategoryTarget{ActorId: actor}
	rawId, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	in.Id = &rawId
	rawCategoryId, err := request.ParseID(req.CategoryId)
	if err != nil {
		return out, err
	}
	in.CategoryId = &rawCategoryId
	middleware.MarkDispatch(ctx, "rhythm")
	v, err := s.Rhythm.RemoveRhythmCategory(ctx, in)
	return draftResult(ctx, req.Id, v, err)
}
