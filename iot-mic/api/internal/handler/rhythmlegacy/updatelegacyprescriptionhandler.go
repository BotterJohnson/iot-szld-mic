package rhythmlegacy

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/rhythmlegacy"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// UpdateLegacyPrescriptionHandler 修改二级处方。
func UpdateLegacyPrescriptionHandler(s *svc.ServiceContext) http.HandlerFunc {
	return write(s, "rhythm_prescription", rhythmlegacy.UpdateLegacyPrescription)
}
