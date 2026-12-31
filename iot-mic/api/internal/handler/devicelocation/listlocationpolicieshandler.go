package devicelocation

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/devicelocation"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// ListLocationPoliciesHandler 分页查询定位策略与当月用量，仅允许访问已授权的管理端入口。
func ListLocationPoliciesHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 当前动作和角色范围只由网关鉴权流程提供。
	return admin.Query(s, "location_policy.read", []string{"page", "pageSize"}, func(ctx context.Context, _ int64, req *types.LocationPage) (types.LocationPolicies, error) {
		return devicelocation.ListLocationPolicies(ctx, s, req)
	})
}
