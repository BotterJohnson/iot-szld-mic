package platformfiles

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// GetPrivateFile 核对私有文件状态。
func GetPrivateFile(ctx context.Context, s *svc.ServiceContext, actor int64, req *types.PrivateFileTarget) (types.PrivateFileInfo, error) {
	var out types.PrivateFileInfo
	in, err := target(ctx, actor, req.Id)
	if err != nil {
		return out, err
	}
	middleware.MarkDispatch(ctx, "platform")
	v, err := s.Platform.GetPrivateFile(ctx, in)
	if err != nil {
		return out, err
	}
	return metadata(v, actor, in.AllUploaders, req.Id)
}
