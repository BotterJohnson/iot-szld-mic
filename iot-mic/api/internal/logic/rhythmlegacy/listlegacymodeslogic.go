package rhythmlegacy

import (
	"context"
	"strconv"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/rhythm"
)

// ListLegacyModes 分页查询独立设备模式。
func ListLegacyModes(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.LegacyPage) (types.LegacyModeList, error) {
	var out types.LegacyModeList
	if !validPage(req.Page, req.PageSize, req.Keyword) {
		return out, status.ErrBadRequest
	}
	in := &rhythm.LegacyPage{ActorId: actor, Keyword: req.Keyword, Enabled: req.Enabled, Page: req.Page, PageSize: req.PageSize}

	middleware.MarkDispatch(ctx, "rhythm")
	result, err := s.Rhythm.ListLegacyModes(ctx, in)
	if err != nil {
		return out, err
	}
	if result == nil || result.Total < int64(len(result.Items)) || len(result.Items) > int(req.PageSize) {
		return out, status.ErrUnavailable
	}
	out.Total = result.Total
	out.Items = make([]types.LegacyMode, 0, len(result.Items))
	for _, v := range result.Items {
		if v == nil {
			return types.LegacyModeList{}, status.ErrUnavailable
		}
		out.Items = append(out.Items, types.LegacyMode{
			Id: strconv.FormatInt(v.Id, 10), Code: v.Code, Name: v.Name, NameEn: v.NameEn, Icon: v.Icon, Animation: v.Animation, Color: v.Color,
			Enabled: v.Enabled, SortOrder: v.SortOrder, Rate: v.Rate,
			ProtocolValue: v.ProtocolValue, DurationMinutes: v.DurationMinutes,
		})
	}
	return out, nil
}
