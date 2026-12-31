package deviceops

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/deviceops"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// StopDeviceRunHandler 提交停止指令。
func StopDeviceRunHandler(s *svc.ServiceContext) http.HandlerFunc {
	return write(s, "device_command.send", deviceops.StopDeviceRun)
}
