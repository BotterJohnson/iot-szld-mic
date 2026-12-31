package rhythmdrafts

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/rhythmdrafts"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// ListRhythmVersionsHandler 分页查看律动版本。
func ListRhythmVersionsHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 使用本次授权的主体。
	run := func(ctx context.Context, actor int64, req *types.RhythmVersionQuery) (types.RhythmVersionList, error) {
		return rhythmdrafts.ListRhythmVersions(ctx, s, actor, req)
	}
	return admin.Query(s, "rhythm.read", []string{"page", "pageSize", "keyword", "status"}, run)
}
