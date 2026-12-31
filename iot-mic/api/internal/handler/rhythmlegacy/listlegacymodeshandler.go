package rhythmlegacy

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/rhythmlegacy"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// ListLegacyModesHandler 分页查询独立设备模式。
func ListLegacyModesHandler(s *svc.ServiceContext) http.HandlerFunc {
	return query(s, rhythmlegacy.ListLegacyModes)
}
