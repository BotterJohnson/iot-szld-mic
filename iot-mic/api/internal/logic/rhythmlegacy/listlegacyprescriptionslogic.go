package rhythmlegacy

import (
	"context"
	"strconv"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/rhythm"
)

// ListLegacyPrescriptions 分页查询二级处方。
func ListLegacyPrescriptions(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.LegacyRxPage) (types.LegacyRxList, error) {
	var out types.LegacyRxList
	if !validPage(req.Page, req.PageSize, req.Keyword) {
		return out, status.ErrBadRequest
	}
	in := &rhythm.LegacyRxPage{ActorId: actor, Keyword: req.Keyword, Enabled: req.Enabled, Page: req.Page, PageSize: req.PageSize}
	if req.GroupId != "" {
		id, err := request.ParseID(req.GroupId)
		if err != nil {
			return out, err
		}
		in.GroupId = &id
	}
	middleware.MarkDispatch(ctx, "rhythm")
	result, err := s.Rhythm.ListLegacyPrescriptions(ctx, in)
	if err != nil {
		return out, err
	}
	if result == nil || result.Total < int64(len(result.Items)) || len(result.Items) > int(req.PageSize) {
		return out, status.ErrUnavailable
	}
	out.Total = result.Total
	out.Items = make([]types.LegacyRx, 0, len(result.Items))
	for _, v := range result.Items {
		if v == nil {
			return types.LegacyRxList{}, status.ErrUnavailable
		}
		out.Items = append(out.Items, types.LegacyRx{
			Id: strconv.FormatInt(v.Id, 10), Code: v.Code, Name: v.Name, NameEn: v.NameEn, Icon: v.Icon, Animation: v.Animation, Color: v.Color,
			Enabled: v.Enabled, SortOrder: v.SortOrder, Rate: v.Rate,
			ProtocolValue: v.ProtocolValue, DurationMinutes: v.DurationMinutes,
			GroupId: strconv.FormatInt(v.GroupId, 10), GroupEnabled: v.GroupEnabled,
		})
	}
	return out, nil
}
