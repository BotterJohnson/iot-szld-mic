package deviceops

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/deviceops"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// AddDeviceRepairHandler 追加故障维修记录。
func AddDeviceRepairHandler(s *svc.ServiceContext) http.HandlerFunc {
	return write(s, "device_fault.repair", deviceops.AddDeviceRepair)
}
