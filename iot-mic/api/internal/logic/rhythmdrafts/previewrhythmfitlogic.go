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

// PreviewRhythmFit 模拟型号与能力适配。
func PreviewRhythmFit(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.RhythmFitPreview) (types.RhythmFitResult, error) {
	var out types.RhythmFitResult
	in := &rhythm.RhythmFitPreview{ActorId: actor}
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
	if req.ModelId != nil {
		rawModelId, err := request.ParseID(*req.ModelId)
		if err != nil {
			return out, err
		}
		in.ModelId = &rawModelId
	}
	if req.Capabilities == nil {
		return out, status.ErrBadRequest
	}
	in.Capabilities = req.Capabilities
	middleware.MarkDispatch(ctx, "rhythm")
	v, err := s.Rhythm.PreviewRhythmFit(ctx, in)

	if err != nil {
		return out, err
	}
	if v == nil {
		return out, status.ErrUnavailable
	}
	out.Matched = v.Matched
	out.ModelMatched = v.ModelMatched
	out.MissingCapabilities = append([]string{}, v.MissingCapabilities...)
	return out, nil
}
