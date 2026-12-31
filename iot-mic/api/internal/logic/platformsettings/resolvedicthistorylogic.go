package platformsettings

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
)

// ResolveDictHistory 回显历史字典值，操作者仅从当前会话取得。
func ResolveDictHistory(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.DictionaryHistoryQuery) (types.SettingDictItem, error) {
	var out types.SettingDictItem
	if req.Code == "" || req.Value == "" {
		return out, status.ErrBadRequest
	}

	in := &platform.DictionaryHistoryQuery{ActorId: actor, Code: req.Code, Value: req.Value}
	middleware.MarkDispatch(ctx, "platform")
	result, err := s.Platform.ResolveDictHistory(ctx, in)
	if err != nil {
		return out, err
	}
	if result == nil || result.Value != req.Value {
		return out, status.ErrUnavailable
	}
	return viewSettingDictItem(result), nil
}
