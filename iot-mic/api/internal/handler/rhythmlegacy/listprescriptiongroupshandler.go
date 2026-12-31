package rhythmlegacy

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/rhythmlegacy"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// ListPrescriptionGroupsHandler 分页查询一级处方分类。
func ListPrescriptionGroupsHandler(s *svc.ServiceContext) http.HandlerFunc {
	return query(s, rhythmlegacy.ListPrescriptionGroups)
}
