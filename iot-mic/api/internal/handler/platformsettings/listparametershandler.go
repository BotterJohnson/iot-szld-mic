package platformsettings

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/platformsettings"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// ListParametersHandler 分页检索系统参数。
func ListParametersHandler(s *svc.ServiceContext) http.HandlerFunc {
	return query(s, "platform_config.read", platformsettings.ListParameters, "keyword", "page", "pageSize", "enabled", "groupId")
}
