package platformfiles

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
)

// ListFileCategories 分页查看私有文件分类。
func ListFileCategories(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.FileCategoryFilter) (types.FileCategoryList, error) {
	var out types.FileCategoryList
	if !validPage(req.Page, req.PageSize, req.Keyword) {
		return out, status.ErrBadRequest
	}
	in := &platform.FileCategoryFilter{ActorId: actor, Keyword: req.Keyword, Enabled: req.Enabled, Page: req.Page, PageSize: req.PageSize}
	middleware.MarkDispatch(ctx, "platform")
	list, err := s.Platform.ListFileCategories(ctx, in)
	if err != nil {
		return out, err
	}
	if list == nil || list.Total < int64(len(list.Items)) || len(list.Items) > int(req.PageSize) {
		return out, status.ErrUnavailable
	}
	out.Total = list.Total
	out.Items = make([]types.FileCategoryInfo, 0, len(list.Items))
	for _, v := range list.Items {
		if v == nil {
			return types.FileCategoryList{}, status.ErrUnavailable
		}
		out.Items = append(out.Items, types.FileCategoryInfo{Id: decimal(v.Id), Code: v.Code, Name: v.Name, Description: v.Description, SortOrder: v.SortOrder, Enabled: v.Enabled})
	}
	return out, nil
}
