package platformsettings

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/platformsettings"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// ListDictItemsHandler 分页检索字典条目。
func ListDictItemsHandler(s *svc.ServiceContext) http.HandlerFunc {
	return query(s, "platform_dict.read", platformsettings.ListDictItems, "keyword", "page", "pageSize", "enabled", "typeId")
}
