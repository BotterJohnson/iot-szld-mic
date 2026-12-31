package devicecatalog

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/devicecatalog"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// UpdateHardwareHandler 编辑硬件码。
func UpdateHardwareHandler(s *svc.ServiceContext) http.HandlerFunc {
	return write(s, "device_hardware", devicecatalog.UpdateHardware)
}
