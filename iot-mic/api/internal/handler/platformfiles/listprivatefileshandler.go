package platformfiles

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/platformfiles"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// ListPrivateFilesHandler 分页查询私有文件。
func ListPrivateFilesHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 由网关从本次认证结果取得操作者，不接受调用方自报身份。
	return admin.Query(s, "platform_file.read", []string{"page", "pageSize", "keyword", "status", "categoryId"}, func(ctx context.Context, actor int64, req *types.PrivateFileFilter) (types.PrivateFileList, error) {
		return platformfiles.ListPrivateFiles(ctx, s, actor, req)
	})
}
