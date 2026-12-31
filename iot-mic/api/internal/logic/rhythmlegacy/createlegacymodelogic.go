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

// CreateLegacyMode 新增独立设备模式。
func CreateLegacyMode(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.LegacyNewMode) (types.LegacySaved, error) {
	var out types.LegacySaved
	if !validFields(req.Name, req.Icon, req.Animation, req.Enabled, req.SortOrder, req.Rate) || strings.TrimSpace(req.Code) == "" || !validProtocol(req.ProtocolValue, req.Rate, req.DurationMinutes) {
		return out, status.ErrBadRequest
	}

	middleware.MarkDispatch(ctx, "rhythm")
	v, err := s.Rhythm.CreateLegacyMode(ctx, &rhythm.LegacyNewMode{
		ActorId: actor, Code: req.Code, Name: req.Name, NameEn: req.NameEn, Icon: req.Icon, Animation: req.Animation, Color: req.Color,
		Enabled: req.Enabled, SortOrder: req.SortOrder, Rate: req.Rate,
		ProtocolValue: req.ProtocolValue, DurationMinutes: req.DurationMinutes,
	})
	return saved(ctx, "", v, err)
}
