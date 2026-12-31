package rhythmreleases

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/rhythm"
)

// PublishRhythmRelease 发布草稿或重新启用版本。
func PublishRhythmRelease(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.RhythmReleaseTarget) (types.RhythmReleaseResult, error) {
	id, err := request.ParseID(req.Id)
	if err != nil {
		return types.RhythmReleaseResult{}, err
	}
	in := &rhythm.RhythmReleaseTarget{ActorId: actor, Id: &id}

	middleware.MarkDispatch(ctx, "rhythm")
	v, err := s.Rhythm.PublishRhythmRelease(ctx, in)
	return releaseResult(ctx, id, v, err)
}
