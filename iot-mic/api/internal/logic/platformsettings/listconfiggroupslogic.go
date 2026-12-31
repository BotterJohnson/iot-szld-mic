package platformsettings

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
)

// ListConfigGroups 分页检索参数分组，操作者仅从当前会话取得。
func ListConfigGroups(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.SettingPage) (types.SettingConfigGroupList, error) {
	var out types.SettingConfigGroupList
	if !validPage(req.Page, req.PageSize, req.Keyword) {
		return out, status.ErrBadRequest
	}

	in := &platform.SettingPage{ActorId: actor, Keyword: req.Keyword, Enabled: req.Enabled, Page: req.Page, PageSize: req.PageSize}
	middleware.MarkDispatch(ctx, "platform")
	result, err := s.Platform.ListConfigGroups(ctx, in)
	if err != nil {
		return out, err
	}
	if result == nil || result.Total < int64(len(result.Items)) || len(result.Items) > int(req.PageSize) {
		return out, status.ErrUnavailable
	}
	out.Total = result.Total
	out.Items = make([]types.SettingConfigGroup, 0, len(result.Items))
	for _, v := range result.Items {
		if v == nil {
			return types.SettingConfigGroupList{}, status.ErrUnavailable
		}
		out.Items = append(out.Items, viewSettingConfigGroup(v))
	}
	return out, nil
}
