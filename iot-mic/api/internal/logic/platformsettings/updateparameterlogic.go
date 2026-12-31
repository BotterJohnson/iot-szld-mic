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

// UpdateParameter 修改或启停系统参数，操作者仅从当前会话取得。
func UpdateParameter(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.EditParameter) (types.SettingSaved, error) {
	var out types.SettingSaved
	id, err := request.ParseID(req.Id)
	if err != nil {
		return out, err
	}
	parent, err := request.ParseID(req.GroupId)
	if err != nil {
		return out, err
	}
	if req.Name == "" || !singleValue(req.StringValue, req.NumberValue, req.BooleanValue) || req.Enabled == nil {
		return out, status.ErrBadRequest
	}

	in := &platform.EditParameter{ActorId: actor, Id: &id, Name: req.Name, Description: req.Description, GroupId: &parent, StringValue: req.StringValue, NumberValue: req.NumberValue, BooleanValue: req.BooleanValue, Enabled: req.Enabled}
	middleware.MarkDispatch(ctx, "platform")
	result, err := s.Platform.UpdateParameter(ctx, in)
	return saved(ctx, req.Id, result, err)
}
