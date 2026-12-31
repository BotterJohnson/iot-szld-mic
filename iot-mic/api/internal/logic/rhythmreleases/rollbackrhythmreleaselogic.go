package rhythmreleases

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/rhythm"
)

// RollbackRhythmRelease 将默认版回退至历史版本。
func RollbackRhythmRelease(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.RhythmRollbackTarget) (types.RhythmReleaseResult, error) {
	id, err := request.ParseID(req.Id)
	if err != nil {
		return types.RhythmReleaseResult{}, err
	}
	in := &rhythm.RhythmRollbackTarget{ActorId: actor, Id: &id}
	if req.DisableId != nil {
		other, err := request.ParseID(*req.DisableId)
		if err != nil || other == id {
			return types.RhythmReleaseResult{}, status.ErrBadRequest
		}
		in.DisableId = &other
	}
	middleware.MarkDispatch(ctx, "rhythm")
	v, err := s.Rhythm.RollbackRhythmRelease(ctx, in)
	return releaseResult(ctx, id, v, err)
}
