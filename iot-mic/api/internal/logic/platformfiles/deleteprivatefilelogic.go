package platformfiles

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
)

// DeletePrivateFile 标记删除并返回删除时间。
func DeletePrivateFile(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.PrivateFileTarget) (types.PrivateFileInfo, error) {
	var out types.PrivateFileInfo
	in, err := target(ctx, actor, req.Id)
	if err != nil {
		return out, err
	}
	middleware.MarkDispatch(ctx, "platform")
	v, err := s.Platform.DeletePrivateFile(ctx, in)
	if err != nil {
		return out, err
	}
	if v.GetStatus() != "deleted" {
		return out, status.ErrUnavailable
	}
	info, err := metadata(v, actor, in.AllUploaders, req.Id)
	if err != nil {
		return out, err
	}
	middleware.MarkAdminChange(ctx, &identity.AdminChange{ChangedFields: []string{"status", "deleted_at"}})
	return info, nil
}
