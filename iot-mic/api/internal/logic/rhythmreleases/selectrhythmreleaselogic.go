package rhythmreleases

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/rhythmdrafts"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/rhythm"
)

// SelectRhythmRelease 按客户端版本预览已发布目录。
func SelectRhythmRelease(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.RhythmSelectionQuery) (types.RhythmVersionDetail, error) {
	middleware.MarkDispatch(ctx, "rhythm")
	v, err := s.Rhythm.SelectRhythmRelease(ctx, &rhythm.RhythmSelectionQuery{ActorId: actor, DataVersion: req.DataVersion})
	if err != nil {
		return types.RhythmVersionDetail{}, err
	}
	if v.GetStatus() != "published" {
		return types.RhythmVersionDetail{}, status.ErrUnavailable
	}
	return rhythmdrafts.VersionDetail(v)
}
