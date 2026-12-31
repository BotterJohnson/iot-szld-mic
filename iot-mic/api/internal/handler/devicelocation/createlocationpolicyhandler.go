package devicelocation

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/devicelocation"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// CreateLocationPolicyHandler 新建定位策略，仅允许访问已授权的管理端入口。
func CreateLocationPolicyHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 当前动作和角色范围只由网关鉴权流程提供。
	return admin.JSON(s, "location_policy.write", "location_policy", func(ctx context.Context, _ int64, req *types.LocationNewPolicy) (types.LocationSaved, error) {
		return devicelocation.CreateLocationPolicy(ctx, s, req)
	})
}
