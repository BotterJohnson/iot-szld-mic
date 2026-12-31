package platformfiles

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/platformfiles"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// ListFileCategoriesHandler 分页查看私有文件分类。
func ListFileCategoriesHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 由网关从本次认证结果取得操作者，不接受调用方自报身份。
	return admin.Query(s, "platform_file.read", []string{"page", "pageSize", "keyword", "enabled"}, func(ctx context.Context, actor int64, req *types.FileCategoryFilter) (types.FileCategoryList, error) {
		return platformfiles.ListFileCategories(ctx, s, actor, req)
	})
}
