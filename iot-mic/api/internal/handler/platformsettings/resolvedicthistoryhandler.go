package platformsettings

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/platformsettings"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// ResolveDictHistoryHandler 回显历史字典值。
func ResolveDictHistoryHandler(s *svc.ServiceContext) http.HandlerFunc {
	return query(s, "platform_dict.read", platformsettings.ResolveDictHistory, "code", "value")
}
