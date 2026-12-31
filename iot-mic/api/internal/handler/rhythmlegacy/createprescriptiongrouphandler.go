package rhythmlegacy

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/rhythmlegacy"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
)

// CreatePrescriptionGroupHandler 新增一级处方分类。
func CreatePrescriptionGroupHandler(s *svc.ServiceContext) http.HandlerFunc {
	return write(s, "rhythm_prescription_group", rhythmlegacy.CreatePrescriptionGroup)
}
