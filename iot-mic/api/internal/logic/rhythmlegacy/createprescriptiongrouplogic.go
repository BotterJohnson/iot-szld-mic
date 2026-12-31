package rhythmlegacy

import (
	"context"

	"strings"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/rhythm"
)

// CreatePrescriptionGroup 新增一级处方分类。
func CreatePrescriptionGroup(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.LegacyNewGroup) (types.LegacySaved, error) {
	var out types.LegacySaved
	if !validFields(req.Name, req.Icon, req.Animation, req.Enabled, req.SortOrder, req.Rate) || strings.TrimSpace(req.Code) == "" {
		return out, status.ErrBadRequest
	}

	middleware.MarkDispatch(ctx, "rhythm")
	v, err := s.Rhythm.CreatePrescriptionGroup(ctx, &rhythm.LegacyNewGroup{
		ActorId: actor, Code: req.Code, Name: req.Name, NameEn: req.NameEn, Icon: req.Icon, Animation: req.Animation, Color: req.Color,
		Enabled: req.Enabled, SortOrder: req.SortOrder, Rate: req.Rate,
	})
	return saved(ctx, "", v, err)
}
