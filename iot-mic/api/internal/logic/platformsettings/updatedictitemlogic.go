package platformsettings

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
)

// UpdateDictItem 修改或启停字典条目，操作者仅从当前会话取得。
func UpdateDictItem(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.EditDictItem) (types.SettingSaved, error) {
	var out types.SettingSaved
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	if req.Label == "" || req.SortOrder == nil || req.Enabled == nil {
		return out, status.ErrBadRequest
	}

	in := &platform.EditDictItem{ActorId: actor, Id: &id, Label: req.Label, Color: req.Color, Icon: req.Icon, SortOrder: req.SortOrder, Enabled: req.Enabled}
	middleware.MarkDispatch(ctx, "platform")
	result, err := s.Platform.UpdateDictItem(ctx, in)
	return saved(ctx, req.Id, result, err)
}
