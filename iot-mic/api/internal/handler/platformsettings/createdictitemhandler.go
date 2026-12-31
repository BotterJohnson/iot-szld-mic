package platformsettings

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/platformsettings"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// CreateDictItemHandler 新增字典条目。
func CreateDictItemHandler(s *svc.ServiceContext) http.HandlerFunc {
	return write(s, "platform_dict.write", "dict_item", platformsettings.CreateDictItem)
}
