package platformsettings

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/platformsettings"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// UpdateDictTypeHandler 修改或启停字典类型。
func UpdateDictTypeHandler(s *svc.ServiceContext) http.HandlerFunc {
	return write(s, "platform_dict.write", "dict_type", platformsettings.UpdateDictType)
}
