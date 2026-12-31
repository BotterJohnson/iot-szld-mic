// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package auth

import (
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"net"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/auth"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 登录管理端
func LoginHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	// 凭证只从 JSON 正文读取，限流来源取连接对端，忽略客户端伪造的转发地址。
	return sameOrigin(svcCtx.Config.Mode, func(w http.ResponseWriter, r *http.Request) {
		var req types.LoginRequest
		if request.DecodeJSON(r, &req, 4096) != nil || req.Username == "" || req.Username != strings.TrimSpace(req.Username) || utf8.RuneCountInString(req.Username) > 64 || len(req.Password) == 0 || len(req.Password) > 256 {
			httpx.ErrorCtx(r.Context(), w, status.ErrBadRequest)
			return
		}
		ip, _, _ := net.SplitHostPort(r.RemoteAddr)
		session, err := auth.NewLoginLogic(r.Context(), svcCtx).Login(&req, ip)
		respondSession(w, r, svcCtx, session, err, true)
	})
}
