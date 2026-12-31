package deviceops

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/deviceops"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// ApplyDeviceModeHandler 提交模式切换指令。
func ApplyDeviceModeHandler(s *svc.ServiceContext) http.HandlerFunc {
	return write(s, "device_command.send", deviceops.ApplyDeviceMode)
}
