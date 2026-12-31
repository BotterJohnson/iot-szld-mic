package devicecatalog

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/devicecatalog"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// ListHardwareHandler 分页查询硬件码。
func ListHardwareHandler(s *svc.ServiceContext) http.HandlerFunc {
	return query(s, devicecatalog.ListHardware)
}
