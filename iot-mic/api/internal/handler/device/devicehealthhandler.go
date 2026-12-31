// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package device

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/device"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 检查设备管理服务
func DeviceHealthHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := device.NewDeviceHealthLogic(r.Context(), svcCtx)
		resp, err := l.DeviceHealth()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
