package devicecatalog

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/devicecatalog"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// CreateHardwareHandler 新增硬件码。
func CreateHardwareHandler(s *svc.ServiceContext) http.HandlerFunc {
	return write(s, "device_hardware", devicecatalog.CreateHardware)
}
