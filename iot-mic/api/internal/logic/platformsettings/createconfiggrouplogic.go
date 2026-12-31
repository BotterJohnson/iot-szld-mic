package platformsettings

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
)

// CreateConfigGroup 新增参数分组，操作者仅从当前会话取得。
func CreateConfigGroup(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.NewConfigGroup) (types.SettingSaved, error) {
	var out types.SettingSaved
	if req.Code == "" || req.Name == "" || req.SortOrder == nil || req.Enabled == nil {
		return out, status.ErrBadRequest
	}

	in := &platform.NewConfigGroup{ActorId: actor, Code: req.Code, Name: req.Name, Description: req.Description, SortOrder: req.SortOrder, Enabled: req.Enabled}
	middleware.MarkDispatch(ctx, "platform")
	result, err := s.Platform.CreateConfigGroup(ctx, in)
	return saved(ctx, "", result, err)
}
