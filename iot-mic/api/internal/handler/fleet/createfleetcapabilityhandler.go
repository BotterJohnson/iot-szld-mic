package fleet

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/fleet"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// CreateFleetCapabilityHandler 按本次会话权限新增能力。
func CreateFleetCapabilityHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 仅读取本次鉴权结果，禁止从外部传入操作者和范围。
	run := func(ctx context.Context, _ int64, req *types.FleetCapabilityCreateRequest) (types.FleetResult, error) {
		out, err := fleet.CreateFleetCapability(ctx, s, admin.DeviceAccess(ctx), req)
		if err == nil {
			admin.Target(ctx, out.Id)
		}
		return out, err
	}
	return admin.JSON(s, "device_catalog.write", "device_capability", run)
}
