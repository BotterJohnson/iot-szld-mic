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

// CreateParameter 新增系统参数，操作者仅从当前会话取得。
func CreateParameter(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.NewParameter) (types.SettingSaved, error) {
	var out types.SettingSaved
	parent, err := request.ParseID(req.GroupId)
	if err != nil {
		return out, err
	}
	if req.Name == "" || req.ConfigKey == "" || !singleValue(req.StringValue, req.NumberValue, req.BooleanValue) || req.Enabled == nil {
		return out, status.ErrBadRequest
	}

	in := &platform.NewParameter{ActorId: actor, Name: req.Name, Description: req.Description, ConfigKey: req.ConfigKey, GroupId: &parent, StringValue: req.StringValue, NumberValue: req.NumberValue, BooleanValue: req.BooleanValue, Enabled: req.Enabled}
	middleware.MarkDispatch(ctx, "platform")
	result, err := s.Platform.CreateParameter(ctx, in)
	return saved(ctx, "", result, err)
}
