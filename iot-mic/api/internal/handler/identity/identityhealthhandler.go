// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package identity

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/identity"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 检查身份与权限服务
func IdentityHealthHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := identity.NewIdentityHealthLogic(r.Context(), svcCtx)
		resp, err := l.IdentityHealth()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
