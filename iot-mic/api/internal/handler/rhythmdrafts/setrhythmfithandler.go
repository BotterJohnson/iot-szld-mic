package rhythmdrafts

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/rhythmdrafts"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// SetRhythmFitHandler 设置模式适配条件。
func SetRhythmFitHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 使用本次授权的主体，审计目标固定为版本主键。
	run := func(ctx context.Context, actor int64, req *types.RhythmFitInput) (types.RhythmDraftResult, error) {
		out, err := rhythmdrafts.SetRhythmFit(ctx, s, actor, req)
		if err == nil {
			admin.Target(ctx, out.VersionId)
		}
		return out, err
	}
	return admin.JSON(s, "rhythm.write", "rhythm_version", run)
}
