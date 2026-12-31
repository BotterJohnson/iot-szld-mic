package devicecatalog

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/devicecatalog"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// UpdateProductHandler 编辑产品。
func UpdateProductHandler(s *svc.ServiceContext) http.HandlerFunc {
	return write(s, "device_product", devicecatalog.UpdateProduct)
}
