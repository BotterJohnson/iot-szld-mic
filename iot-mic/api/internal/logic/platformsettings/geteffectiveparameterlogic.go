package platformsettings

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
)

// GetEffectiveParameter 按键读取有效参数，操作者仅从当前会话取得。
func GetEffectiveParameter(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.ParameterLookup) (types.SettingParameter, error) {
	var out types.SettingParameter
	if req.ConfigKey == "" {
		return out, status.ErrBadRequest
	}

	in := &platform.ParameterLookup{ActorId: actor, ConfigKey: req.ConfigKey}
	middleware.MarkDispatch(ctx, "platform")
	result, err := s.Platform.GetEffectiveParameter(ctx, in)
	if err != nil {
		return out, err
	}
	if !validParameter(result) || !result.Enabled || !result.GroupEnabled || result.ConfigKey != req.ConfigKey {
		return out, status.ErrUnavailable
	}
	return viewSettingParameter(result), nil
}
