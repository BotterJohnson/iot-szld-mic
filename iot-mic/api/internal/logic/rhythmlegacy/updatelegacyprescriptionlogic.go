package rhythmlegacy

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/rhythm"
)

// UpdateLegacyPrescription 修改二级处方。
func UpdateLegacyPrescription(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.LegacyEditRx) (types.LegacySaved, error) {
	var out types.LegacySaved
	if !validFields(req.Name, req.Icon, req.Animation, req.Enabled, req.SortOrder, req.Rate) || !validProtocol(req.ProtocolValue, req.Rate, req.DurationMinutes) {
		return out, status.ErrBadRequest
	}
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	group, err := request.ParseID(req.GroupId)
	if err != nil {
		return out, err
	}
	middleware.MarkDispatch(ctx, "rhythm")
	v, err := s.Rhythm.UpdateLegacyPrescription(ctx, &rhythm.LegacyEditRx{
		ActorId: actor, Id: &id, Name: req.Name, NameEn: req.NameEn, Icon: req.Icon, Animation: req.Animation, Color: req.Color,
		Enabled: req.Enabled, SortOrder: req.SortOrder, Rate: req.Rate,
		ProtocolValue: req.ProtocolValue, DurationMinutes: req.DurationMinutes,
		GroupId: &group,
	})
	return saved(ctx, req.Id, v, err)
}
