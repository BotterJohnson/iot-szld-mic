package devicelocation

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/devicelocation"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// UpdateLocationPolicyHandler 更新策略、总开关与月预算，仅允许访问已授权的管理端入口。
func UpdateLocationPolicyHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 当前动作和角色范围只由网关鉴权流程提供。
	return admin.JSON(s, "location_policy.write", "location_policy", func(ctx context.Context, _ int64, req *types.LocationEditPolicy) (types.LocationSaved, error) {
		return devicelocation.UpdateLocationPolicy(ctx, s, req)
	})
}
