package platformfiles

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
)

// UpdateFileCategory 修改或启停私有文件分类。
func UpdateFileCategory(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.EditFileCategory) (types.FileCategorySaved, error) {
	var out types.FileCategorySaved
	id, err := request.ParseID(req.Id)
	if err != nil || !validCategory(req.Name, req.Description, req.Enabled, req.SortOrder) {
		return out, status.ErrBadRequest
	}
	in := &platform.EditFileCategory{ActorId: actor, Id: &id, Name: req.Name, Description: req.Description, Enabled: req.Enabled, SortOrder: req.SortOrder}
	middleware.MarkDispatch(ctx, "platform")
	v, err := s.Platform.UpdateFileCategory(ctx, in)
	return categorySaved(ctx, req.Id, v, err)
}
