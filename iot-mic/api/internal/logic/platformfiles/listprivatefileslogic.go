package platformfiles

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
)

// ListPrivateFiles 分页查询私有文件。
func ListPrivateFiles(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.PrivateFileFilter) (types.PrivateFileList, error) {
	var out types.PrivateFileList
	if !validPage(req.Page, req.PageSize, req.Keyword) {
		return out, status.ErrBadRequest
	}
	switch req.Status {
	case "", "ready", "pending", "deleted":
	default:
		return out, status.ErrBadRequest
	}
	in := &platform.PrivateFileFilter{ActorId: actor, AllUploaders: admin.Allows(ctx, "platform_file.all"), Page: req.Page, PageSize: req.PageSize, Status: req.Status, Keyword: req.Keyword}
	if req.CategoryId != "" {
		id, err := request.ParseID(req.CategoryId)
		if err != nil {
			return out, err
		}
		in.CategoryId = &id
	}
	middleware.MarkDispatch(ctx, "platform")
	list, err := s.Platform.ListPrivateFiles(ctx, in)
	if err != nil {
		return out, err
	}
	if list == nil || list.Total < int64(len(list.Items)) || len(list.Items) > int(req.PageSize) {
		return out, status.ErrUnavailable
	}
	out.Total = list.Total
	out.Items = make([]types.PrivateFileInfo, 0, len(list.Items))
	for _, v := range list.Items {
		info, err := metadata(v, actor, in.AllUploaders, "")
		if err != nil {
			return types.PrivateFileList{}, err
		}
		out.Items = append(out.Items, info)
	}
	return out, nil
}
