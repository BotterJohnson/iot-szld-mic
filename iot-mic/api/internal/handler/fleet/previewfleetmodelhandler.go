package fleet

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/fleet"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// PreviewFleetModelHandler 按本次会话权限预览改型号后的能力。
func PreviewFleetModelHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 仅读取本次鉴权结果，禁止从外部传入操作者和范围。
	run := func(ctx context.Context, _ int64, req *types.FleetPreviewRequest) (types.FleetPreview, error) {
		return fleet.PreviewFleetModel(ctx, s, admin.DeviceAccess(ctx), req)
	}
	return admin.JSON(s, "device.update", "", run)
}
