package rhythmdrafts

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/rhythmdrafts"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// UpdateRhythmCategoryHandler 编辑分类与目录顺序。
func UpdateRhythmCategoryHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 使用本次授权的主体，审计目标固定为版本主键。
	run := func(ctx context.Context, actor int64, req *types.RhythmCategoryUpdate) (types.RhythmDraftResult, error) {
		out, err := rhythmdrafts.UpdateRhythmCategory(ctx, s, actor, req)
		if err == nil {
			admin.Target(ctx, out.VersionId)
		}
		return out, err
	}
	return admin.JSON(s, "rhythm.write", "rhythm_version", run)
}
