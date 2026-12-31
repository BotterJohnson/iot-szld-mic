package devicecatalog

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/devicecatalog"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// SetProductStatusHandler 启停产品。
func SetProductStatusHandler(s *svc.ServiceContext) http.HandlerFunc {
	return write(s, "device_product", devicecatalog.SetProductStatus)
}
