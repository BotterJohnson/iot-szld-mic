package devicelocation

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/devicelocation"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// ListLocationTasksHandler 查询设备定位任务，仅允许访问已授权的管理端入口。
func ListLocationTasksHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 当前动作和角色范围只由网关鉴权流程提供。
	return admin.Query(s, "location.read", []string{"requestId", "page", "pageSize"}, func(ctx context.Context, _ int64, req *types.LocationTaskQuery) (types.LocationTasks, error) {
		return devicelocation.ListLocationTasks(ctx, s, req)
	})
}
