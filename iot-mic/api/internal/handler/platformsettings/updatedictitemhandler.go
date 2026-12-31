package platformsettings

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/platformsettings"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// UpdateDictItemHandler 修改或启停字典条目。
func UpdateDictItemHandler(s *svc.ServiceContext) http.HandlerFunc {
	return write(s, "platform_dict.write", "dict_item", platformsettings.UpdateDictItem)
}
