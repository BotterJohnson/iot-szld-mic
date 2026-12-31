package platformnotices

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/platformnotices"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// ListPlatformNoticesHandler 查询公告管理列表。
func ListPlatformNoticesHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 按路由动作核验当前会话，操作主体只取自授权结果。
	return admin.Query(s, "platform_notice.read", []string{"audience", "status", "page", "pageSize", "keyword"}, func(ctx context.Context, actor int64, req *types.PlatformNoticeQuery) (types.PlatformNoticeList, error) {
		return platformnotices.ListPlatformNotices(ctx, s, actor, req)

	})
}
