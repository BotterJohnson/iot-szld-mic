package rhythmlegacy

import (
	"context"

	"strings"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/rhythm"
)

// CreateLegacyPrescription 新增二级处方。
func CreateLegacyPrescription(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.LegacyNewRx) (types.LegacySaved, error) {
	var out types.LegacySaved
	if !validFields(req.Name, req.Icon, req.Animation, req.Enabled, req.SortOrder, req.Rate) || strings.TrimSpace(req.Code) == "" || !validProtocol(req.ProtocolValue, req.Rate, req.DurationMinutes) {
		return out, status.ErrBadRequest
	}

	group, err := request.ParseID(req.GroupId)
	if err != nil {
		return out, err
	}
	middleware.MarkDispatch(ctx, "rhythm")
	v, err := s.Rhythm.CreateLegacyPrescription(ctx, &rhythm.LegacyNewRx{
		ActorId: actor, Code: req.Code, Name: req.Name, NameEn: req.NameEn, Icon: req.Icon, Animation: req.Animation, Color: req.Color,
		Enabled: req.Enabled, SortOrder: req.SortOrder, Rate: req.Rate,
		ProtocolValue: req.ProtocolValue, DurationMinutes: req.DurationMinutes,
		GroupId: &group,
	})
	return saved(ctx, "", v, err)
}
