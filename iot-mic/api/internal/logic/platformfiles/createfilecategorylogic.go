package platformfiles

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
)

// CreateFileCategory 创建私有文件分类。
func CreateFileCategory(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.NewFileCategory) (types.FileCategorySaved, error) {
	var out types.FileCategorySaved
	if !categoryCode.MatchString(req.Code) || !validCategory(req.Name, req.Description, req.Enabled, req.SortOrder) {
		return out, status.ErrBadRequest
	}
	in := &platform.NewFileCategory{ActorId: actor, Code: req.Code, Name: req.Name, Description: req.Description, Enabled: req.Enabled, SortOrder: req.SortOrder}
	middleware.MarkDispatch(ctx, "platform")
	v, err := s.Platform.CreateFileCategory(ctx, in)
	return categorySaved(ctx, "", v, err)
}
