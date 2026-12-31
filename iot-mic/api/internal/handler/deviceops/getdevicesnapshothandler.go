package deviceops

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/deviceops"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// GetDeviceSnapshotHandler 读取设备运行快照。
func GetDeviceSnapshotHandler(s *svc.ServiceContext) http.HandlerFunc {
	return query(s, "device_telemetry.read", deviceops.GetDeviceSnapshot)
}
