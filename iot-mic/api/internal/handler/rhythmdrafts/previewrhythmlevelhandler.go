package rhythmdrafts

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/rhythmdrafts"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// PreviewRhythmLevelHandler 预检档位分段。
func PreviewRhythmLevelHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 使用本次授权的主体。
	run := func(ctx context.Context, actor int64, req *types.RhythmLevelPreview) (types.RhythmLevelCheck, error) {
		return rhythmdrafts.PreviewRhythmLevel(ctx, s, actor, req)
	}
	return admin.JSON(s, "rhythm.read", "", run)
}
