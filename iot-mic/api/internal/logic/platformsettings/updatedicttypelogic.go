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

// UpdateDictType 修改或启停字典类型，操作者仅从当前会话取得。
func UpdateDictType(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.EditDictType) (types.SettingSaved, error) {
	var out types.SettingSaved
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	if req.Name == "" || req.SortOrder == nil || req.Enabled == nil {
		return out, status.ErrBadRequest
	}

	in := &platform.EditDictType{ActorId: actor, Id: &id, Name: req.Name, Description: req.Description, SortOrder: req.SortOrder, Enabled: req.Enabled}
	middleware.MarkDispatch(ctx, "platform")
	result, err := s.Platform.UpdateDictType(ctx, in)
	return saved(ctx, req.Id, result, err)
}
