// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package platform

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/platform"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 检查平台公共能力服务
func PlatformHealthHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := platform.NewPlatformHealthLogic(r.Context(), svcCtx)
		resp, err := l.PlatformHealth()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
