package rhythmlegacy

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/rhythmlegacy"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// UpdatePrescriptionGroupHandler 修改一级处方分类。
func UpdatePrescriptionGroupHandler(s *svc.ServiceContext) http.HandlerFunc {
	return write(s, "rhythm_prescription_group", rhythmlegacy.UpdatePrescriptionGroup)
}
