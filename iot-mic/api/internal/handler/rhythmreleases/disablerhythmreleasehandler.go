package rhythmreleases

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/rhythmreleases"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// DisableRhythmReleaseHandler 停用已发布版本。
func DisableRhythmReleaseHandler(s *svc.ServiceContext) http.HandlerFunc {
	return releaseWrite(s, "rhythm.publish", rhythmreleases.DisableRhythmRelease)
}
