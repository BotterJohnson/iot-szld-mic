package deviceops

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/deviceops"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// ListDeviceFaultsHandler 分页查询人工故障反馈。
func ListDeviceFaultsHandler(s *svc.ServiceContext) http.HandlerFunc {
	return query(s, "device_fault.read", deviceops.ListDeviceFaults, "page", "pageSize")
}
