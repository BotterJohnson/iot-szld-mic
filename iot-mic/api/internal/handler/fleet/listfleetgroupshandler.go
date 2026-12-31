package fleet

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/fleet"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// ListFleetGroupsHandler 按本次会话权限读取设备分组树。
func ListFleetGroupsHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 仅读取本次鉴权结果，禁止从外部传入操作者和范围。
	run := func(ctx context.Context, _ int64, req *struct{}) (types.FleetGroups, error) {
		return fleet.ListFleetGroups(ctx, s, admin.DeviceAccess(ctx), req)
	}
	return admin.Query(s, "device_catalog.read", nil, run)
}
