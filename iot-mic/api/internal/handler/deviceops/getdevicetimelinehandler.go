package deviceops

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/deviceops"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// GetDeviceTimelineHandler 查询采样心跳和在线区间。
func GetDeviceTimelineHandler(s *svc.ServiceContext) http.HandlerFunc {
	return query(s, "device_telemetry.read", deviceops.GetDeviceTimeline, "fromMs", "toMs")
}
