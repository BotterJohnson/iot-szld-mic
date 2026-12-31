package rhythmdrafts

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/rhythmdrafts"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// PreviewRhythmFitHandler 模拟型号与能力适配。
func PreviewRhythmFitHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 使用本次授权的主体。
	run := func(ctx context.Context, actor int64, req *types.RhythmFitPreview) (types.RhythmFitResult, error) {
		return rhythmdrafts.PreviewRhythmFit(ctx, s, actor, req)
	}
	return admin.JSON(s, "rhythm.read", "", run)
}
