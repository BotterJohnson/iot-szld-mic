package rhythmdrafts

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/rhythm"
)

// SaveRhythmLevel 保存档位及分段。
func SaveRhythmLevel(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.RhythmLevelInput) (types.RhythmDraftResult, error) {
	var out types.RhythmDraftResult
	in := &rhythm.RhythmLevelInput{ActorId: actor}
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
	if req.LevelId != nil {
		rawLevelId, err := request.ParseID(*req.LevelId)
		if err != nil {
			return out, err
		}
		in.LevelId = &rawLevelId
	}
	in.Code = req.Code
	in.Name = req.Name
	in.NameEn = req.NameEn
	in.StaticRate = req.StaticRate
	in.SortOrder = req.SortOrder
	in.Segments = segments(req.Segments)
	middleware.MarkDispatch(ctx, "rhythm")
	v, err := s.Rhythm.SaveRhythmLevel(ctx, in)
	return draftResult(ctx, req.Id, v, err)
}
