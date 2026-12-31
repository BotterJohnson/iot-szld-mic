// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package integration

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/integration"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 检查外部集成服务
func IntegrationHealthHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := integration.NewIntegrationHealthLogic(r.Context(), svcCtx)
		resp, err := l.IntegrationHealth()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
