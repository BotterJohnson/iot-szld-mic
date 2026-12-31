package platformsettings

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/platformsettings"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// UpdateParameterHandler 修改或启停系统参数。
func UpdateParameterHandler(s *svc.ServiceContext) http.HandlerFunc {
	return write(s, "platform_config.write", "config", platformsettings.UpdateParameter)
}
