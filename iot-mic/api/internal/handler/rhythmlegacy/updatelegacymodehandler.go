package rhythmlegacy

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/rhythmlegacy"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// UpdateLegacyModeHandler 修改独立设备模式。
func UpdateLegacyModeHandler(s *svc.ServiceContext) http.HandlerFunc {
	return write(s, "rhythm_device_mode", rhythmlegacy.UpdateLegacyMode)
}
