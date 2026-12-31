package deviceops

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/deviceops"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// ReportDeviceFaultHandler 登记人工故障和已核验的私有图片。
func ReportDeviceFaultHandler(s *svc.ServiceContext) http.HandlerFunc {
	return write(s, "device_fault.report", deviceops.ReportDeviceFault)
}
