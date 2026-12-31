package fleet

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/fleet"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// PreviewFleetDefaultHandler 按本次会话权限预览型号能力变更影响。
func PreviewFleetDefaultHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 仅读取本次鉴权结果，禁止从外部传入操作者和范围。
	run := func(ctx context.Context, _ int64, req *types.FleetDefaultRequest) (types.FleetImpact, error) {
		return fleet.PreviewFleetDefault(ctx, s, admin.DeviceAccess(ctx), req)
	}
	return admin.JSON(s, "device_catalog.write", "", run)
}
