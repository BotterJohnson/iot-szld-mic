package platformsettings

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/platformsettings"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// UpdateConfigGroupHandler 修改或启停参数分组。
func UpdateConfigGroupHandler(s *svc.ServiceContext) http.HandlerFunc {
	return write(s, "platform_config.write", "config_group", platformsettings.UpdateConfigGroup)
}
