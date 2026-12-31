package rhythmreleases

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/rhythmreleases"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// RefreshRhythmReleaseHandler 手动重建已发布目录缓存。
func RefreshRhythmReleaseHandler(s *svc.ServiceContext) http.HandlerFunc {
	return releaseWrite(s, "rhythm.refresh", rhythmreleases.RefreshRhythmRelease)
}
