package devicecatalog

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/devicecatalog"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// UpdateModelHandler 编辑型号。
func UpdateModelHandler(s *svc.ServiceContext) http.HandlerFunc {
	return write(s, "device_model", devicecatalog.UpdateModel)
}
