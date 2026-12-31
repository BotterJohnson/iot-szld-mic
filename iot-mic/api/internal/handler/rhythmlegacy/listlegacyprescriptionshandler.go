package rhythmlegacy

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/rhythmlegacy"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// ListLegacyPrescriptionsHandler 分页查询二级处方。
func ListLegacyPrescriptionsHandler(s *svc.ServiceContext) http.HandlerFunc {
	return query(s, rhythmlegacy.ListLegacyPrescriptions, "groupId")
}
