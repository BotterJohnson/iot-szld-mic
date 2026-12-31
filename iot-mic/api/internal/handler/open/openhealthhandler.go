// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package open

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/open"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 检查开放平台可用性
func OpenHealthHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := open.NewOpenHealthLogic(r.Context(), svcCtx)
		resp, err := l.OpenHealth()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
