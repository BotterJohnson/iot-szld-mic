package rhythmreleases

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/rhythmreleases"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// SetRhythmDefaultHandler 切换已发布默认版。
func SetRhythmDefaultHandler(s *svc.ServiceContext) http.HandlerFunc {
	return releaseWrite(s, "rhythm.publish", rhythmreleases.SetRhythmDefault)
}
