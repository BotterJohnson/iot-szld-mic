// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package auth

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/auth"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 退出管理端
func LogoutHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	// 与当前 Cookie 冲突时不能清除另一账号的会话。
	return sameOrigin(svcCtx.Config.Mode, func(w http.ResponseWriter, r *http.Request) {
		token, err := sessionCookie(r)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		var access string
		if len(r.Header.Values("Authorization")) != 0 {
			access, err = middleware.BearerToken(r)
			if err != nil {
				httpx.ErrorCtx(r.Context(), w, err)
				return
			}
		}
		revoked, err := auth.NewLogoutLogic(r.Context(), svcCtx).Logout(token, access)
		if revoked {
			setSessionCookie(w, r, "", 0)
		}
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, status.Success(r.Context(), types.LogoutData{LoggedOut: true}))
	})
}
