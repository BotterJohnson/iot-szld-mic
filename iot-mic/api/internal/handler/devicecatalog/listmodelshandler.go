package devicecatalog

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/devicecatalog"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// ListModelsHandler 分页查询型号。
func ListModelsHandler(s *svc.ServiceContext) http.HandlerFunc {
	return query(s, devicecatalog.ListModels, "productId")
}
