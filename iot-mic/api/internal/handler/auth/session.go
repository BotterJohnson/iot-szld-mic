package auth

import (
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/account"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// sessionName 固定区分管理端恢复凭证和其他 Cookie。
const sessionName = "iot_session"

// sameOrigin 只接受同源浏览器或不携带浏览器来源头的直接调用，明文仍要求回环 Host。
func sameOrigin(mode string, next http.HandlerFunc) http.HandlerFunc {
	// 开发 Compose 仅向宿主回环发布端口。只接受核实过的单个 NAT 对端，无配置时仅允许回环。
	var nat net.IP
	if mode == service.DevMode && localdev.Docker() {
		nat = net.ParseIP(os.Getenv("IOT_DOCKER_HTTP_PEER")).To4()
	}
	// 不从转发头推断可信协议和来源，代理须保留原始 Host。
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		scheme := "https://"
		if r.TLS == nil {
			host, _, err := net.SplitHostPort(r.Host)
			if err != nil {
				host = strings.Trim(r.Host, "[]")
			}
			peer, _, _ := net.SplitHostPort(r.RemoteAddr)
			ip := net.ParseIP(peer)
			localHost := strings.EqualFold(host, "localhost") || net.ParseIP(host).IsLoopback()
			localPeer := ip.IsLoopback() || (nat.IsPrivate() && nat.Equal(ip))
			if !localHost || !localPeer {
				httpx.ErrorCtx(r.Context(), w, status.ErrForbidden)
				return
			}
			scheme = "http://"
		}
		origin, site := r.Header.Values("Origin"), r.Header.Values("Sec-Fetch-Site")
		if len(origin) > 1 || len(site) > 1 || len(origin) == 1 && !strings.EqualFold(origin[0], scheme+r.Host) || len(site) == 1 && site[0] != "same-origin" {
			httpx.ErrorCtx(r.Context(), w, status.ErrForbidden)
			return
		}
		next(w, r)
	}
}

// setSessionCookie 登录使用服务端绝对到期时间，退出时用同一作用域删除。
func setSessionCookie(w http.ResponseWriter, r *http.Request, token string, expires int64) {
	maxAge := int(expires - time.Now().Unix())
	if token == "" || maxAge <= 0 {
		maxAge = -1
	}
	http.SetCookie(w, &http.Cookie{Name: sessionName, Value: token, Path: "/api/v1/auth/", Secure: r.TLS != nil, HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: maxAge, Expires: time.Unix(expires, 0).UTC()})
}

// respondSession 恢复凭证只进 HttpOnly Cookie，浏览器正文仅得到访问令牌及可见资料。
func respondSession(w http.ResponseWriter, r *http.Request, svcCtx *svc.ServiceContext, s *identity.SessionReply, err error, login bool) {
	if err != nil {
		httpx.ErrorCtx(r.Context(), w, err)
		return
	}
	if s.GetProfile().GetUserId() <= 0 || s.SessionToken == "" || s.AccessToken == "" || s.AccessExpiresAt <= time.Now().Unix() || s.SessionExpiresAt < s.AccessExpiresAt {
		httpx.ErrorCtx(r.Context(), w, status.ErrUnavailable)
		return
	}
	// 恢复不轮换凭证，迟到的恢复响应不能覆盖另一标签页刚创建的会话。
	if login {
		setSessionCookie(w, r, s.SessionToken, s.SessionExpiresAt)
	}
	w.Header().Set("Cache-Control", "private, no-store")
	data := types.SessionData{Profile: account.Profile(r.Context(), svcCtx, s.Profile), AccessToken: s.AccessToken, AccessExpiresAt: s.AccessExpiresAt, SessionExpiresAt: s.SessionExpiresAt}
	httpx.OkJsonCtx(r.Context(), w, status.Success(r.Context(), data))
}

// sessionCookie 仅取唯一的恢复凭证，防止同名 Cookie 和其他参数造成身份歧义。
func sessionCookie(r *http.Request) (string, error) {
	if err := request.NoParameters(r); err != nil {
		return "", err
	}
	cookies := r.CookiesNamed(sessionName)
	if len(cookies) != 1 || cookies[0].Value == "" {
		return "", status.ErrUnauthorized
	}
	return cookies[0].Value, nil
}
