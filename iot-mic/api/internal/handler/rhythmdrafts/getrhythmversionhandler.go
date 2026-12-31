package rhythmdrafts

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/rhythmdrafts"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// GetRhythmVersionHandler 查看律动版本目录。
func GetRhythmVersionHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 使用本次授权的主体。
	run := func(ctx context.Context, actor int64, req *types.RhythmVersionTarget) (types.RhythmVersionDetail, error) {
		return rhythmdrafts.GetRhythmVersion(ctx, s, actor, req)
	}
	return admin.Query(s, "rhythm.read", nil, run)
}
