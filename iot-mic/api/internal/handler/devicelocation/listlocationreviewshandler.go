package devicelocation

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/devicelocation"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// ListLocationReviewsHandler 查询疑似位置变化，仅允许访问已授权的管理端入口。
func ListLocationReviewsHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 当前动作和角色范围只由网关鉴权流程提供。
	return admin.Query(s, "location.read", []string{"deviceId", "status", "page", "pageSize"}, func(ctx context.Context, _ int64, req *types.LocationReviewQuery) (types.LocationReviews, error) {
		return devicelocation.ListLocationReviews(ctx, s, req)
	})
}
