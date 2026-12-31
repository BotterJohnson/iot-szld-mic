package devicecatalog

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/devicecatalog"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// SetModelStatusHandler 启停型号。
func SetModelStatusHandler(s *svc.ServiceContext) http.HandlerFunc {
	return write(s, "device_model", devicecatalog.SetModelStatus)
}
