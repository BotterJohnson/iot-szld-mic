package devicequery

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/devicequery"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// ListDevicesHandler 只允许提交检索条件和分页，不能指定操作者或设备范围。
func ListDevicesHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 由会话提供当次查询的操作者。
	query := func(ctx context.Context, actorID int64, req *types.DeviceListRequest) (types.DeviceListData, error) {
		return devicequery.ListDevices(ctx, s, actorID, req)
	}
	return admin.Query(s, "device.read", []string{"keyword", "page", "pageSize"}, query)
}
