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

// CreateDictItem 新增字典条目，操作者仅从当前会话取得。
func CreateDictItem(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.NewDictItem) (types.SettingSaved, error) {
	var out types.SettingSaved
	parent, err := request.ParseID(req.TypeId)
	if err != nil {
		return out, err
	}
	if req.Value == "" || req.Label == "" || req.SortOrder == nil || req.Enabled == nil {
		return out, status.ErrBadRequest
	}

	in := &platform.NewDictItem{ActorId: actor, TypeId: &parent, Value: req.Value, Label: req.Label, Color: req.Color, Icon: req.Icon, SortOrder: req.SortOrder, Enabled: req.Enabled}
	middleware.MarkDispatch(ctx, "platform")
	result, err := s.Platform.CreateDictItem(ctx, in)
	return saved(ctx, "", result, err)
}
