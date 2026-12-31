package platformsettings

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/platformsettings"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// CreateDictTypeHandler 新增字典类型。
func CreateDictTypeHandler(s *svc.ServiceContext) http.HandlerFunc {
	return write(s, "platform_dict.write", "dict_type", platformsettings.CreateDictType)
}
