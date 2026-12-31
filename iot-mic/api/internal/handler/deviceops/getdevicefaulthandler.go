package deviceops

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/deviceops"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// GetDeviceFaultHandler 读取故障详情、附件编号和维修时间线。
func GetDeviceFaultHandler(s *svc.ServiceContext) http.HandlerFunc {
	return query(s, "device_fault.read", deviceops.GetDeviceFault)
}
