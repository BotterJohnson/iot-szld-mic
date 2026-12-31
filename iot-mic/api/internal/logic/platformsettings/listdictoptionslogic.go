package platformsettings

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
)

// ListDictOptions 分页查询可选字典条目，操作者仅从当前会话取得。
func ListDictOptions(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.DictionaryOptionsQuery) (types.SettingDictItemList, error) {
	var out types.SettingDictItemList
	if req.Code == "" || !validPage(req.Page, req.PageSize, "") {
		return out, status.ErrBadRequest
	}

	in := &platform.DictionaryOptionsQuery{ActorId: actor, Code: req.Code, Page: req.Page, PageSize: req.PageSize}
	middleware.MarkDispatch(ctx, "platform")
	result, err := s.Platform.ListDictOptions(ctx, in)
	if err != nil {
		return out, err
	}
	if result == nil || result.Total < int64(len(result.Items)) || len(result.Items) > int(req.PageSize) {
		return out, status.ErrUnavailable
	}
	out.Total = result.Total
	out.Items = make([]types.SettingDictItem, 0, len(result.Items))
	for _, v := range result.Items {
		if v == nil || !v.Enabled || !v.TypeEnabled {
			return types.SettingDictItemList{}, status.ErrUnavailable
		}
		out.Items = append(out.Items, viewSettingDictItem(v))
	}
	return out, nil
}
