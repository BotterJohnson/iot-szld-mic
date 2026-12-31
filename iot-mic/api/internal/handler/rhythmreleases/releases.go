package rhythmreleases

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// releaseWrite 统一发布和刷新的路径、严格正文与平台操作审计。
func releaseWrite[Req any](s *svc.ServiceContext, action string, run func(context.Context, *svc.ServiceContext, int64, *Req) (types.RhythmReleaseResult, error)) http.HandlerFunc {
	// 仅使用已核验的主体，动作由路由指定。
	return admin.JSON(s, action, "rhythm_release", func(ctx context.Context, actor int64, req *Req) (types.RhythmReleaseResult, error) {
		return run(ctx, s, actor, req)
	})
}
