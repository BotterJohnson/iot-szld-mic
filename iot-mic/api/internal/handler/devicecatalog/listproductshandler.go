package devicecatalog

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/devicecatalog"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// ListProductsHandler 分页查询产品。
func ListProductsHandler(s *svc.ServiceContext) http.HandlerFunc {
	return query(s, devicecatalog.ListProducts)
}
