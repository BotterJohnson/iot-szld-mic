package platformfiles

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/platformfiles"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// GetPrivateFileHandler 核对私有文件状态。
func GetPrivateFileHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 由网关从本次认证结果取得操作者，不接受调用方自报身份。
	return admin.Query(s, "platform_file.read", nil, func(ctx context.Context, actor int64, req *types.PrivateFileTarget) (types.PrivateFileInfo, error) {
		return platformfiles.GetPrivateFile(ctx, s, actor, req)
	})
}
