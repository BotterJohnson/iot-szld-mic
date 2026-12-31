package platformfiles

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/platformfiles"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// IssuePrivateFileLinkHandler 签发仅限当前用户的短期下载链接。
func IssuePrivateFileLinkHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 由网关从本次认证结果取得操作者，不接受调用方自报身份。
	return admin.JSON(s, "platform_file.download", "file", func(ctx context.Context, actor int64, req *types.PrivateFileTarget) (types.PrivateFileLink, error) {
		return platformfiles.IssuePrivateFileLink(ctx, s, actor, req)
	})
}
