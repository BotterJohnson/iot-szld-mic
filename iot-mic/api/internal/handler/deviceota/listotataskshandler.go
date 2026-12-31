package deviceota

import (
	"context"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/deviceota"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"net/http"
)

// ListOtaTasksHandler 查询有权查看的升级任务。
func ListOtaTasksHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 仅转发当前动作获准的角色范围和已验证的操作者。
	return admin.Query(s, "ota.read", []string{"keyword", "page", "pageSize"}, func(ctx context.Context, _ int64, req *types.OtaPage) (types.OtaTasks, error) {
		return deviceota.ListOtaTasks(ctx, s, admin.DeviceAccess(ctx), req)

	})
}
