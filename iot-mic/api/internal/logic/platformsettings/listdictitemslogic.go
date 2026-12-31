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

// ListDictItems 分页检索字典条目，操作者仅从当前会话取得。
func ListDictItems(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.DictionaryItemPage) (types.SettingDictItemList, error) {
	var out types.SettingDictItemList
	if !validPage(req.Page, req.PageSize, req.Keyword) {
		return out, status.ErrBadRequest
	}
	var parent *int64
	if req.TypeId != "" {
		id, err := request.ParseID(req.TypeId)
		if err != nil {
			return out, err
		}
		parent = &id
	}

	in := &platform.DictionaryItemPage{ActorId: actor, Keyword: req.Keyword, Enabled: req.Enabled, Page: req.Page, PageSize: req.PageSize, TypeId: parent}
	middleware.MarkDispatch(ctx, "platform")
	result, err := s.Platform.ListDictItems(ctx, in)
	if err != nil {
		return out, err
	}
	if result == nil || result.Total < int64(len(result.Items)) || len(result.Items) > int(req.PageSize) {
		return out, status.ErrUnavailable
	}
	out.Total = result.Total
	out.Items = make([]types.SettingDictItem, 0, len(result.Items))
	for _, v := range result.Items {
		if v == nil {
			return types.SettingDictItemList{}, status.ErrUnavailable
		}
		out.Items = append(out.Items, viewSettingDictItem(v))
	}
	return out, nil
}
