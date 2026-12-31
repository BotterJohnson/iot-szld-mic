package deviceops

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/deviceops"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// GetDeviceUsageHandler 汇总并分页查询使用时段。
func GetDeviceUsageHandler(s *svc.ServiceContext) http.HandlerFunc {
	return query(s, "device_telemetry.read", deviceops.GetDeviceUsage, "page", "pageSize")
}
