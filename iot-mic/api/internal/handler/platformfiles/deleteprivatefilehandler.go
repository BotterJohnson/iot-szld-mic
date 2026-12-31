package platformfiles

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/platformfiles"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// DeletePrivateFileHandler 标记删除并返回删除时间。
func DeletePrivateFileHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 由网关从本次认证结果取得操作者，不接受调用方自报身份。
	return admin.Delete(s, "platform_file.delete", "file", func(ctx context.Context, actor int64, req *types.PrivateFileTarget) (types.PrivateFileInfo, error) {
		return platformfiles.DeletePrivateFile(ctx, s, actor, req)
	})
}
