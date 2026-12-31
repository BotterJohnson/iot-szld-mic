package devicecatalog

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/devicecatalog"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// SetHardwareStatusHandler 启停硬件码。
func SetHardwareStatusHandler(s *svc.ServiceContext) http.HandlerFunc {
	return write(s, "device_hardware", devicecatalog.SetHardwareStatus)
}
