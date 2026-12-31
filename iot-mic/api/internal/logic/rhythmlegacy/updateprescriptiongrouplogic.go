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

// UpdatePrescriptionGroup 修改一级处方分类。
func UpdatePrescriptionGroup(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.LegacyEditGroup) (types.LegacySaved, error) {
	var out types.LegacySaved
	if !validFields(req.Name, req.Icon, req.Animation, req.Enabled, req.SortOrder, req.Rate) {
		return out, status.ErrBadRequest
	}
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}

	middleware.MarkDispatch(ctx, "rhythm")
	v, err := s.Rhythm.UpdatePrescriptionGroup(ctx, &rhythm.LegacyEditGroup{
		ActorId: actor, Id: &id, Name: req.Name, NameEn: req.NameEn, Icon: req.Icon, Animation: req.Animation, Color: req.Color,
		Enabled: req.Enabled, SortOrder: req.SortOrder, Rate: req.Rate,
	})
	return saved(ctx, req.Id, v, err)
}
