package platformfiles

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/platformfiles"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// CreateFileCategoryHandler 创建私有文件分类。
func CreateFileCategoryHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 由网关从本次认证结果取得操作者，不接受调用方自报身份。
	return admin.JSON(s, "platform_file.category", "file_category", func(ctx context.Context, actor int64, req *types.NewFileCategory) (types.FileCategorySaved, error) {
		out, err := platformfiles.CreateFileCategory(ctx, s, actor, req)
		if err == nil {
			admin.Target(ctx, out.Id)
		}
		return out, err
	})
}
