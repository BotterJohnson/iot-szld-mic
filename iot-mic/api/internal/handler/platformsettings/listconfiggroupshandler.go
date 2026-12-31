package platformsettings

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/platformsettings"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// ListConfigGroupsHandler 分页检索参数分组。
func ListConfigGroupsHandler(s *svc.ServiceContext) http.HandlerFunc {
	return query(s, "platform_config.read", platformsettings.ListConfigGroups, "keyword", "page", "pageSize", "enabled")
}
