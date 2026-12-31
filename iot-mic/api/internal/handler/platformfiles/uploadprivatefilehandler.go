package platformfiles

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/platformfiles"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// UploadPrivateFileHandler 上传并核验私有文件。
func UploadPrivateFileHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 由网关从本次认证结果取得操作者，不接受调用方自报身份。
	return admin.JSONLimit(s, "platform_file.upload", "file", 4<<20, func(ctx context.Context, actor int64, req *types.PrivateFileUpload) (types.PrivateFileInfo, error) {
		out, err := platformfiles.UploadPrivateFile(ctx, s, actor, req)
		if err == nil {
			admin.Target(ctx, out.Id)
		}
		return out, err
	})
}
