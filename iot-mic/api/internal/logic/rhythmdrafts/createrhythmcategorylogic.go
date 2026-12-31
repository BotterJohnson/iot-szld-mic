package rhythmdrafts

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/rhythm"
)

// CreateRhythmCategory 新增律动分类。
func CreateRhythmCategory(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.RhythmCategoryCreate) (types.RhythmDraftResult, error) {
	var out types.RhythmDraftResult
	in := &rhythm.RhythmCategoryCreate{ActorId: actor}
	rawId, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	in.Id = &rawId
	in.Code = req.Code
	in.Name = req.Name
	in.NameEn = req.NameEn
	in.Icon = req.Icon
	in.SortOrder = req.SortOrder
	middleware.MarkDispatch(ctx, "rhythm")
	v, err := s.Rhythm.CreateRhythmCategory(ctx, in)
	return draftResult(ctx, req.Id, v, err)
}
