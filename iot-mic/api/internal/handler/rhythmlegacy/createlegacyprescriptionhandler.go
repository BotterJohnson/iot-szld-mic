package rhythmlegacy

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/rhythmlegacy"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// CreateLegacyPrescriptionHandler 新增二级处方。
func CreateLegacyPrescriptionHandler(s *svc.ServiceContext) http.HandlerFunc {
	return write(s, "rhythm_prescription", rhythmlegacy.CreateLegacyPrescription)
}
