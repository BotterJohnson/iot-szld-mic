// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package gateway

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/gateway"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 检查网关进程
func LiveHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := gateway.NewLiveLogic(r.Context(), svcCtx)
		resp, err := l.Live()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
