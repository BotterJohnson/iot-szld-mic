// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package auth

import (
	"net"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/auth"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 申请管理端账号
func RegisterHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	// 只从同源 JSON 接收申请；确认密码留在网关，禁用状态和角色由身份服务决定。
	return sameOrigin(svcCtx.Config.Mode, func(w http.ResponseWriter, r *http.Request) {
		var req types.RegisterRequest
		if request.DecodeJSON(r, &req, 4096) != nil ||
			req.Username == "" || strings.TrimSpace(req.Username) != req.Username ||
			strings.ContainsAny(req.Username, "\x00\r\n") || utf8.RuneCountInString(req.Username) > 64 ||
			len(req.Password) < 12 || len(req.Password) > 256 ||
			strings.TrimSpace(req.Password) == "" || req.Password != req.ConfirmPassword {
			httpx.ErrorCtx(r.Context(), w, status.ErrBadRequest)
			return
		}

		ip, _, _ := net.SplitHostPort(r.RemoteAddr)
		l := auth.NewRegisterLogic(r.Context(), svcCtx)
		data, err := l.Register(&req, ip)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, status.Success(r.Context(), data))
	})
}
