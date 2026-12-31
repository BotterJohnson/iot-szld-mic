package rhythmmedia

import (
	"context"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/rhythmmedia"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"net/http"
)

// GetRhythmMediaHandler 读取律动媒体。
func GetRhythmMediaHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 按独立权限核验媒体操作并从会话获取操作者。
	return admin.Query(s, "rhythm_media.read", nil, func(ctx context.Context, actor int64, req *types.RhythmMediaTarget) (types.RhythmMediaContent, error) {
		out, err := rhythmmedia.GetRhythmMedia(ctx, s, actor, req)

		return out, err
	})
}
