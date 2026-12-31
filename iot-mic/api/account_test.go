package main

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
)

// TestAccountAccess 每次访问重新核验权限，登录记录只按可信账号查询，来源受单独的权限控制。
func TestAccountAccess(t *testing.T) {
	serve, id, p := sessionApp(t)
	id.session.Profile.Permissions = []string{"login_log.view", "login_log.source"}
	// 按动作检查授权结果和是否访问来源信息。
	for _, tc := range []struct {
		path, action  string
		failure       error
		want          int
		includeSource bool
	}{
		{"me", "", nil, 200, false},
		{"login-records", "login_log.view", nil, 200, false},
		{"login-records/sources", "login_log.source", nil, 200, true},
		{"login-records", "login_log.view", status.ErrForbidden, 403, false},
		{"login-records", "login_log.view", status.ErrUnauthorized, 401, false},
		{"login-records", "login_log.view", status.ErrUnavailable, 503, false},
		{"login-records?userId=66", "login_log.view", nil, 400, false},
	} {
		id.failure = tc.failure
		id.actions = nil
		p.queries = nil
		req := httptest.NewRequest("GET", "https://example.test/api/v1/account/"+tc.path, nil)
		req.Header.Set("Authorization", "Bearer SECRET_ACCESS")
		req.Header.Set("X-Actor-ID", "66")
		w := httptest.NewRecorder()
		serve(w, req)
		if w.Code != tc.want || len(id.actions) != 1 || id.actions[0].Action != tc.action || id.actions[0].AccessToken != "SECRET_ACCESS" {
			t.Fatalf("%s 授权调用次数 %d，返回 %d", tc.path, len(id.actions), w.Code)
		}
		if tc.want == 200 && tc.path != "me" {
			if len(p.queries) != 1 || p.queries[0].UserId != id.session.Profile.UserId || p.queries[0].IncludeSource != tc.includeSource || strings.Contains(w.Body.String(), "sourceNetwork") != tc.includeSource || !strings.Contains(w.Body.String(), "success") {
				t.Fatalf("%s 登录记录的主体或来源错误", tc.path)
			}
		} else if len(p.queries) > 0 {
			t.Fatalf("%s 不应调用记录服务", tc.path)
		}
		if tc.path == "me" && (!strings.Contains(w.Body.String(), "9007199254740993") || strings.Contains(w.Body.String(), "SECRET_")) {
			t.Fatal("个人资料账户不匹配或泄漏令牌")
		}
	}
	id.session.Profile.Permissions = []string{"login_log.source"}
	req := httptest.NewRequest("GET", "https://example.test/api/v1/account/login-records/sources", nil)
	req.Header.Set("Authorization", "Bearer SECRET_ACCESS")
	w := httptest.NewRecorder()
	serve(w, req)
	if w.Code != 403 || len(p.queries) > 0 {
		t.Fatal("缺少记录查看权却访问了来源")
	}
}
