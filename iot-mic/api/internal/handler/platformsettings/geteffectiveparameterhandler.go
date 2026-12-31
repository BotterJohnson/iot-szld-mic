package platformsettings

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/platformsettings"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// GetEffectiveParameterHandler 按键读取有效参数。
func GetEffectiveParameterHandler(s *svc.ServiceContext) http.HandlerFunc {
	return query(s, "platform_config.read", platformsettings.GetEffectiveParameter, "configKey")
}
