package rhythmreleases

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/rhythmreleases"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// PublishRhythmReleaseHandler 发布草稿或重新启用版本。
func PublishRhythmReleaseHandler(s *svc.ServiceContext) http.HandlerFunc {
	return releaseWrite(s, "rhythm.publish", rhythmreleases.PublishRhythmRelease)
}
