package devicecatalog

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/devicecatalog"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// CreateProductHandler 新增产品。
func CreateProductHandler(s *svc.ServiceContext) http.HandlerFunc {
	return write(s, "device_product", devicecatalog.CreateProduct)
}
