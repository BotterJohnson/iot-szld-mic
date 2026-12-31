package platformsettings

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/platformsettings"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// ListDictOptionsHandler 分页查询可选字典条目。
func ListDictOptionsHandler(s *svc.ServiceContext) http.HandlerFunc {
	return query(s, "platform_dict.read", platformsettings.ListDictOptions, "code", "page", "pageSize")
}
