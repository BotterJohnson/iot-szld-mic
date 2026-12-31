package account

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// sessionRead 只核验当前人的会话。
const sessionRead = admin.SessionRead

// protected 本人查询除管理端公共授权外，还需禁止外部参数指定账号。
func protected(s *svc.ServiceContext, action string, next func(http.ResponseWriter, *http.Request, *identity.Profile)) http.HandlerFunc {
	// 参数校验发生在身份核验后，拒绝时沿用同一访问审计。
	return admin.Protected(s, action, func(w http.ResponseWriter, r *http.Request, p *identity.Profile) {
		if err := request.NoParameters(r); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		next(w, r, p)
	})
}
