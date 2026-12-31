package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/config"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
	"google.golang.org/grpc"
)

// identityStub 注入认证结果并捕获身份服务的强类型请求。
type identityStub struct {
	identity.Identity
	checkClient   checkClient[identity.CheckRequest, identity.CheckResponse]
	session       *identity.SessionReply
	result        string
	failure       error
	logins        []*identity.LoginRequest
	logouts       []*identity.LogoutRequest
	restores      []*identity.RestoreRequest
	actions       []*identity.AuthenticateRequest
	registrations []*identity.RegisterRequest
	captchas      []*identity.CreateCaptchaRequest
}

// Check 探活只转到受控替身，未涉及的管理 RPC 由各自用例提供。
func (s *identityStub) Check(ctx context.Context, req *identity.CheckRequest, opts ...grpc.CallOption) (*identity.CheckResponse, error) {
	return s.checkClient.Check(ctx, req, opts...)
}

// CreateCaptcha 返回标记图片，记录实际用途、来源和换图参数。
func (s *identityStub) CreateCaptcha(_ context.Context, req *identity.CreateCaptchaRequest, _ ...grpc.CallOption) (*identity.CreateCaptchaReply, error) {
	s.captchas = append(s.captchas, req)
	return &identity.CreateCaptchaReply{ChallengeId: captchaID, Image: "SECRET_IMAGE", ExpiresAt: time.Now().Unix() + 120}, s.failure
}

// Register 记录实际转交的注册申请，替身不创建用户或签发凭据。
func (s *identityStub) Register(_ context.Context, req *identity.RegisterRequest, _ ...grpc.CallOption) (*identity.RegisterReply, error) {
	s.registrations = append(s.registrations, req)
	return &identity.RegisterReply{PendingApproval: true}, s.failure
}

// Login 只从 RPC 入参记录凭证，业务失败仍给网关提供内部审计结果。
func (s *identityStub) Login(_ context.Context, req *identity.LoginRequest, _ ...grpc.CallOption) (*identity.LoginReply, error) {
	s.logins = append(s.logins, req)
	reply := &identity.LoginReply{Result: s.result}
	if s.session != nil {
		reply.UserId = &s.session.Profile.UserId
	}
	if s.result == "success" {
		reply.Session = s.session
	}
	return reply, s.failure
}

// Restore 记录实际传入的恢复令牌。
func (s *identityStub) Restore(_ context.Context, req *identity.RestoreRequest, _ ...grpc.CallOption) (*identity.SessionReply, error) {
	s.restores = append(s.restores, req)
	return s.session, s.failure
}

// Logout 捕捉主动退出和审计失败后的会话撤销。
func (s *identityStub) Logout(_ context.Context, req *identity.LogoutRequest, _ ...grpc.CallOption) (*identity.LogoutReply, error) {
	s.logouts = append(s.logouts, req)
	return &identity.LogoutReply{UserId: s.session.GetProfile().GetUserId()}, s.failure
}

// Authenticate 记录可信的令牌和固定动作，模拟授权结果随请求变化。
func (s *identityStub) Authenticate(_ context.Context, req *identity.AuthenticateRequest, _ ...grpc.CallOption) (*identity.Profile, error) {
	s.actions = append(s.actions, req)
	return s.session.GetProfile(), s.failure
}

// GetAvatar 默认模拟没有设置头像的会话，带头像的场景由专用替身覆盖。
func (s *identityStub) GetAvatar(context.Context, *identity.GetAvatarRequest, ...grpc.CallOption) (*identity.AvatarReply, error) {
	return &identity.AvatarReply{}, nil
}

// platformStub 捕获登录审计和本人记录查询。
type platformStub struct {
	platform.Platform
	checkClient checkClient[platform.CheckRequest, platform.CheckResponse]
	failure     error
	logins      []*platform.RecordLoginRequest
	logouts     []*platform.RecordLogoutRequest
	queries     []*platform.RecentLoginsRequest
}

// Check 复用平台探活替身，不请求真实审计服务。
func (s *platformStub) Check(ctx context.Context, req *platform.CheckRequest, opts ...grpc.CallOption) (*platform.CheckResponse, error) {
	return s.checkClient.Check(ctx, req, opts...)
}

// RecordLogin 记录登录审计边界和故障。
func (s *platformStub) RecordLogin(_ context.Context, req *platform.RecordLoginRequest, _ ...grpc.CallOption) (*platform.AuditReply, error) {
	s.logins = append(s.logins, req)
	return &platform.AuditReply{}, s.failure
}

// RecordLogout 记录退出审计的可信主体。
func (s *platformStub) RecordLogout(_ context.Context, req *platform.RecordLogoutRequest, _ ...grpc.CallOption) (*platform.AuditReply, error) {
	s.logouts = append(s.logouts, req)
	return &platform.AuditReply{}, s.failure
}

// RecentLogins 下游即使多返回来源，普通视图也不得下发。
func (s *platformStub) RecentLogins(_ context.Context, req *platform.RecentLoginsRequest, _ ...grpc.CallOption) (*platform.RecentLoginsReply, error) {
	s.queries = append(s.queries, req)
	return &platform.RecentLoginsReply{Items: []*platform.LoginRecord{{Result: "success", OccurredAt: 12345, SourceNetwork: "192.0.2.0/24"}}}, s.failure
}

// sessionApp 复用正式生成路由，只替换真实身份和平台客户端。
func sessionApp(t *testing.T) (http.HandlerFunc, *identityStub, *platformStub) {
	t.Helper()
	now := time.Now().Unix()
	id := &identityStub{result: "success", session: &identity.SessionReply{
		Profile:     &identity.Profile{UserId: 9007199254740993, Username: "demo", Permissions: []string{"account.view", "login_log.view", "login_log.source"}},
		AccessToken: "SECRET_ACCESS", SessionToken: "SECRET_COOKIE", AccessExpiresAt: now + 900, SessionExpiresAt: now + 28800,
	}}
	p := &platformStub{}
	// 使用测试客户端隔离真实数据。
	server := newGateway(testConfig(t), func(c config.Config) *svc.ServiceContext {
		return &svc.ServiceContext{Config: c, Identity: id, Platform: p}
	})
	return buildHTTP(t, server).Serve, id, p
}

// loginJSON 使用带标识的虚构凭据检查日志和响应是否泄漏。
const loginJSON = `{"username":"demo","password":"SECRET_PASSWORD",` + captchaPayload + `}`

// authRequest 构建同源的浏览器请求，故意带上不可信的转发地址。
func authRequest(action, body string) *http.Request {
	r := httptest.NewRequest("POST", "https://example.test/api/v1/auth/"+action, strings.NewReader(body))
	r.Header.Set("Origin", "https://example.test")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	r.Header.Set("X-Forwarded-For", "203.0.113.111")
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	return r
}

// TestLoginSession 核验浏览器令牌隔离、审计和敏感日志。
func TestLoginSession(t *testing.T) {
	serve, id, p := sessionApp(t)
	logs := captureLogs(t)
	w := httptest.NewRecorder()
	serve(w, authRequest("login", loginJSON))
	if w.Code != 200 || len(id.logins) != 1 || len(p.logins) != 1 {
		t.Fatalf("登录 %d，身份/审计次数 %d/%d", w.Code, len(id.logins), len(p.logins))
	}
	checkCaptchaSubmission(t, id.logins[0].ChallengeId, id.logins[0].Points)
	// 只核验公开的令牌、用户标识及追踪号。
	var response struct {
		TraceID string
		// 这里只读取登录成功响应的业务数据。
		Data struct {
			AccessToken string
			// 确认超过 JavaScript 安全整数范围的账号仍是字符串。
			Profile struct{ UserID string }
		}
	}
	if json.Unmarshal(w.Body.Bytes(), &response) != nil || response.Data.AccessToken != "SECRET_ACCESS" || response.Data.Profile.UserID != "9007199254740993" || strings.Contains(w.Body.String(), "SECRET_COOKIE") {
		t.Fatal("会话 JSON 不符合契约")
	}
	checkTrace(t, response.TraceID)
	cookies := w.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != "iot_session" || cookies[0].Value != "SECRET_COOKIE" || cookies[0].Path != "/api/v1/auth/" || !cookies[0].HttpOnly || !cookies[0].Secure || cookies[0].SameSite != http.SameSiteStrictMode || cookies[0].MaxAge > 28800 || cookies[0].MaxAge < 28790 || w.Header().Get("Cache-Control") != "private, no-store" {
		t.Fatal("会话 Cookie 或缓存策略不安全")
	}
	if p.logins[0].GetUserId() != id.session.Profile.UserId || p.logins[0].Result != "success" || p.logins[0].Source != "192.0.2.0/24" || p.logins[0].RequestId != response.TraceID || strings.Contains(logs.String(), "SECRET_") {
		t.Fatal("登录审计来源、主体、追踪号或日志脱敏有误")
	}
}

// TestLoginAuditUnavailable 审计未确认时撤销新会话，禁止下发令牌。
func TestLoginAuditUnavailable(t *testing.T) {
	serve, id, p := sessionApp(t)
	p.failure = errors.New("SECRET_DOWNSTREAM")
	w := httptest.NewRecorder()
	serve(w, authRequest("login", loginJSON))
	if w.Code != 503 || len(id.logouts) != 1 || id.logouts[0].SessionToken != id.session.SessionToken || len(w.Result().Cookies()) != 0 || strings.Contains(w.Body.String(), "SECRET_") {
		t.Fatalf("审计异常返回 %d，回滚次数 %d", w.Code, len(id.logouts))
	}
}

// TestLoginRestrictions 同源及回环限制先于认证，错误凭证和禁用账号具有相同的公开结果。
func TestLoginRestrictions(t *testing.T) {
	serve, id, p := sessionApp(t)
	for _, origin := range []string{"https://cross.test", "http://example.test", "null"} {
		req := authRequest("login", loginJSON)
		req.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		serve(w, req)
		if w.Code != 403 || len(id.logins) != 0 {
			t.Fatalf("跨源 %s 返回 %d", origin, w.Code)
		}
	}
	// 同时核对 HTTP 入口的主机和真实连接对端。
	for _, tc := range []struct {
		host, peer string
		want       int
	}{
		{"localhost:5173", "192.0.2.1:1111", 403}, {"example.test", "127.0.0.1:1111", 403}, {"127.0.0.1:5173", "127.0.0.1:1111", 200},
	} {
		req := httptest.NewRequest("POST", "http://"+tc.host+"/api/v1/auth/login", strings.NewReader(loginJSON))
		req.RemoteAddr = tc.peer
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		serve(w, req)
		if w.Code != tc.want || tc.want == 200 && (len(w.Result().Cookies()) != 1 || w.Result().Cookies()[0].Secure) {
			t.Fatalf("本地 HTTP 预期 %d 实际 %d", tc.want, w.Code)
		}
	}
	for _, result := range []string{"failure", "denied"} {
		id.result = result
		w := httptest.NewRecorder()
		serve(w, authRequest("login", loginJSON))
		if w.Code != 401 || len(w.Result().Cookies()) != 0 || strings.Contains(w.Body.String(), "demo") || p.logins[len(p.logins)-1].Result != result {
			t.Fatalf("凭证拒绝 %s 返回 %d", result, w.Code)
		}
	}
}

// TestRestoreLogout Cookie 只能来自唯一同名条目，恢复成功或失败均不得覆盖其他标签页的新会话。
func TestRestoreLogout(t *testing.T) {
	serve, id, p := sessionApp(t)
	for _, action := range []string{"restore", "logout"} {
		for _, cookie := range []string{"", "iot_session=a; iot_session=b"} {
			req := authRequest(action, "")
			req.Header.Set("Cookie", cookie)
			w := httptest.NewRecorder()
			serve(w, req)
			if w.Code != 401 || len(id.restores)+len(id.logouts) != 0 {
				t.Fatalf("%s 无效 Cookie 返回 %d", action, w.Code)
			}
		}
	}
	id.session.SessionExpiresAt = time.Now().Unix() + 1200
	req := authRequest("restore", "")
	req.Header.Set("Cookie", "other=x; iot_session=SECRET_COOKIE")
	w := httptest.NewRecorder()
	serve(w, req)
	if w.Code != 200 || len(id.restores) != 1 || id.restores[0].SessionToken != "SECRET_COOKIE" || len(w.Header().Values("Set-Cookie")) != 0 {
		t.Fatalf("恢复会话失败 %d", w.Code)
	}
	id.failure = status.ErrUnauthorized
	w = httptest.NewRecorder()
	serve(w, req)
	if w.Code != 401 || len(w.Header().Values("Set-Cookie")) != 0 {
		t.Fatalf("会话无效时覆盖了 Cookie，返回 %d", w.Code)
	}
	req = authRequest("logout", "")
	req.Header.Set("Cookie", "iot_session=SECRET_COOKIE")
	req.Header.Set("Authorization", "Bearer SECRET_ACCESS")
	id.failure = status.ErrConflict
	w = httptest.NewRecorder()
	serve(w, req)
	if w.Code != 409 || len(w.Result().Cookies()) > 0 || len(p.logouts) != 0 {
		t.Fatalf("冲突凭证错误退出 %d", w.Code)
	}
	id.failure = nil
	w = httptest.NewRecorder()
	serve(w, req)
	if w.Code != 200 || len(w.Result().Cookies()) != 1 || w.Result().Cookies()[0].MaxAge != -1 || len(id.logouts) != 2 || id.logouts[1].AccessToken != "SECRET_ACCESS" || id.logouts[1].SessionToken != "SECRET_COOKIE" || len(p.logouts) != 1 || p.logouts[0].UserId != id.session.Profile.UserId {
		t.Fatalf("退出未完成撤销或审计 %d", w.Code)
	}
}
