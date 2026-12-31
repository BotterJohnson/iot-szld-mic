package platformfiles

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/platformfiles"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// UpdateFileCategoryHandler 修改或启停私有文件分类。
func UpdateFileCategoryHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 由网关从本次认证结果取得操作者，不接受调用方自报身份。
	return admin.JSON(s, "platform_file.category", "file_category", func(ctx context.Context, actor int64, req *types.EditFileCategory) (types.FileCategorySaved, error) {
		return platformfiles.UpdateFileCategory(ctx, s, actor, req)
	})
}
