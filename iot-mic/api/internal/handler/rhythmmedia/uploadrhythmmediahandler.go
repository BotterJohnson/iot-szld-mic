package rhythmmedia

import (
	"context"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/rhythmmedia"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"net/http"
)

// UploadRhythmMediaHandler 上传律动媒体。
func UploadRhythmMediaHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 按独立权限核验媒体操作并从会话获取操作者。
	return admin.JSONLimit(s, "rhythm_media.write", "rhythm_media", 4<<20, func(ctx context.Context, actor int64, req *types.RhythmMediaUpload) (types.RhythmMediaSaved, error) {
		out, err := rhythmmedia.UploadRhythmMedia(ctx, s, actor, req)
		if err == nil {
			admin.Target(ctx, out.Id)
		}
		return out, err
	})
}
