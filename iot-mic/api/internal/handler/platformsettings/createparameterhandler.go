package platformsettings

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/platformsettings"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// CreateParameterHandler 新增系统参数。
func CreateParameterHandler(s *svc.ServiceContext) http.HandlerFunc {
	return write(s, "platform_config.write", "config", platformsettings.CreateParameter)
}
