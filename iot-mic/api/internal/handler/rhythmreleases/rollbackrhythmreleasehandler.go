package rhythmreleases

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/rhythmreleases"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// RollbackRhythmReleaseHandler 将默认版回退至历史版本。
func RollbackRhythmReleaseHandler(s *svc.ServiceContext) http.HandlerFunc {
	return releaseWrite(s, "rhythm.publish", rhythmreleases.RollbackRhythmRelease)
}
