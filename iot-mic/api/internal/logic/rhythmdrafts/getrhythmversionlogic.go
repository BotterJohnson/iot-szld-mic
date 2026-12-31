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

// GetRhythmVersion 查看律动版本目录。
func GetRhythmVersion(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.RhythmVersionTarget) (types.RhythmVersionDetail, error) {
	var out types.RhythmVersionDetail
	in := &rhythm.RhythmVersionTarget{ActorId: actor}
	rawId, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	in.Id = &rawId
	middleware.MarkDispatch(ctx, "rhythm")
	v, err := s.Rhythm.GetRhythmVersion(ctx, in)

	if err != nil {
		return out, err
	}
	if v == nil {
		return out, status.ErrUnavailable
	}
	if v.Id != rawId {
		return out, status.ErrUnavailable
	}
	return VersionDetail(v)
}
