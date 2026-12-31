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

// ListParameters 分页检索系统参数，操作者仅从当前会话取得。
func ListParameters(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.ParameterPage) (types.SettingParameterList, error) {
	var out types.SettingParameterList
	if !validPage(req.Page, req.PageSize, req.Keyword) {
		return out, status.ErrBadRequest
	}
	var parent *int64
	if req.GroupId != "" {
		id, err := request.ParseID(req.GroupId)
		if err != nil {
			return out, err
		}
		parent = &id
	}

	in := &platform.ParameterPage{ActorId: actor, Keyword: req.Keyword, Enabled: req.Enabled, Page: req.Page, PageSize: req.PageSize, GroupId: parent}
	middleware.MarkDispatch(ctx, "platform")
	result, err := s.Platform.ListParameters(ctx, in)
	if err != nil {
		return out, err
	}
	if result == nil || result.Total < int64(len(result.Items)) || len(result.Items) > int(req.PageSize) {
		return out, status.ErrUnavailable
	}
	out.Total = result.Total
	out.Items = make([]types.SettingParameter, 0, len(result.Items))
	for _, v := range result.Items {
		if v == nil || !validParameter(v) {
			return types.SettingParameterList{}, status.ErrUnavailable
		}
		out.Items = append(out.Items, viewSettingParameter(v))
	}
	return out, nil
}
