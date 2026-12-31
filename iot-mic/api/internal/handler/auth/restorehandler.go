// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package auth

import (
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/auth"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 恢复管理端会话
func RestoreHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	// 恢复只接受同源 Cookie，失败时不将凭证复制到错误响应。
	return sameOrigin(svcCtx.Config.Mode, func(w http.ResponseWriter, r *http.Request) {
		token, err := sessionCookie(r)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		session, err := auth.NewRestoreLogic(r.Context(), svcCtx).Restore(token)
		respondSession(w, r, svcCtx, session, err, false)
	})
}
