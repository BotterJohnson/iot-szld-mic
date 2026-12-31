package deviceops

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/deviceops"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// ListDeviceCommandsHandler 按请求号回查或分页查询通信记录。
func ListDeviceCommandsHandler(s *svc.ServiceContext) http.HandlerFunc {
	return query(s, "device_command.read", deviceops.ListDeviceCommands, "page", "pageSize", "requestId")
}
