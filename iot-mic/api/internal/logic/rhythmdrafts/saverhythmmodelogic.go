package rhythmdrafts

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/rhythm"
)

// SaveRhythmMode 保存律动模式。
func SaveRhythmMode(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.RhythmModeInput) (types.RhythmDraftResult, error) {
	var out types.RhythmDraftResult
	in := &rhythm.RhythmModeInput{ActorId: actor}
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
	if req.ModeId != nil {
		rawModeId, err := request.ParseID(*req.ModeId)
		if err != nil {
			return out, err
		}
		in.ModeId = &rawModeId
	}
	in.Code = req.Code
	in.Name = req.Name
	in.NameEn = req.NameEn
	in.Icon = req.Icon
	in.Background = req.Background
	in.SortOrder = req.SortOrder
	middleware.MarkDispatch(ctx, "rhythm")
	v, err := s.Rhythm.SaveRhythmMode(ctx, in)
	return draftResult(ctx, req.Id, v, err)
}
