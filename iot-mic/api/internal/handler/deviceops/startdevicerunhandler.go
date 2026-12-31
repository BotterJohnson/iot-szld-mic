package deviceops

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/deviceops"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// StartDeviceRunHandler 提交启动指令。
func StartDeviceRunHandler(s *svc.ServiceContext) http.HandlerFunc {
	return write(s, "device_command.send", deviceops.StartDeviceRun)
}
