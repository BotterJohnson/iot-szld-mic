package rhythmdrafts

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/rhythm"
)

// UpdateRhythmCategory 编辑分类与目录顺序。
func UpdateRhythmCategory(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.RhythmCategoryUpdate) (types.RhythmDraftResult, error) {
	var out types.RhythmDraftResult
	in := &rhythm.RhythmCategoryUpdate{ActorId: actor}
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
	in.SortOrder = req.SortOrder
	if req.Content != nil {
		in.Content = &rhythm.RhythmCategoryContent{Name: req.Content.Name, NameEn: req.Content.NameEn, Icon: req.Content.Icon}
	}
	middleware.MarkDispatch(ctx, "rhythm")
	v, err := s.Rhythm.UpdateRhythmCategory(ctx, in)
	return draftResult(ctx, req.Id, v, err)
}
