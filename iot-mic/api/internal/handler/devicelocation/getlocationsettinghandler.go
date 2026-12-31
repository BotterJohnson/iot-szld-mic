package devicelocation

import (
	"context"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/devicelocation"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
)

// GetLocationSettingHandler 查询设备定位设置，仅允许访问已授权的管理端入口。
func GetLocationSettingHandler(s *svc.ServiceContext) http.HandlerFunc {
	// 当前动作和角色范围只由网关鉴权流程提供。
	return admin.Query(s, "location.read", nil, func(ctx context.Context, _ int64, req *types.LocationDevice) (types.LocationSetting, error) {
		return devicelocation.GetLocationSetting(ctx, s, req)
	})
}
