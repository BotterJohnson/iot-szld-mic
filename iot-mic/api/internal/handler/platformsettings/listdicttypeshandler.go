package platformsettings

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/platformsettings"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// ListDictTypesHandler 分页检索字典类型。
func ListDictTypesHandler(s *svc.ServiceContext) http.HandlerFunc {
	return query(s, "platform_dict.read", platformsettings.ListDictTypes, "keyword", "page", "pageSize", "enabled")
}
