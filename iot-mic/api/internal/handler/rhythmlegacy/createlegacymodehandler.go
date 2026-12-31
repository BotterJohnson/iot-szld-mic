package rhythmlegacy

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/rhythmlegacy"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// CreateLegacyModeHandler 新增独立设备模式。
func CreateLegacyModeHandler(s *svc.ServiceContext) http.HandlerFunc {
	return write(s, "rhythm_device_mode", rhythmlegacy.CreateLegacyMode)
}
