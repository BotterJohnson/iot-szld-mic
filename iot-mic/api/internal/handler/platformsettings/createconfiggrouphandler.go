package platformsettings

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/platformsettings"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// CreateConfigGroupHandler 新增参数分组。
func CreateConfigGroupHandler(s *svc.ServiceContext) http.HandlerFunc {
	return write(s, "platform_config.write", "config_group", platformsettings.CreateConfigGroup)
}
