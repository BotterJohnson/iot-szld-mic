package devicecatalog

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/devicecatalog"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// CreateModelHandler 新增型号。
func CreateModelHandler(s *svc.ServiceContext) http.HandlerFunc {
	return write(s, "device_model", devicecatalog.CreateModel)
}
