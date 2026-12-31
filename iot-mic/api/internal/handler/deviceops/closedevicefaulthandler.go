package deviceops

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/deviceops"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// CloseDeviceFaultHandler 登记最终结果并关闭故障单。
func CloseDeviceFaultHandler(s *svc.ServiceContext) http.HandlerFunc {
	return write(s, "device_fault.repair", deviceops.CloseDeviceFault)
}
