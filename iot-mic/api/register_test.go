package main

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"google.golang.org/grpc/codes"
	grpcstatus "google.golang.org/grpc/status"
)

// registerBody 是测试专用的注册表单，确认密码只应在网关校验。
type registerBody struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Confirm  string `json:"confirmPassword"`
}

// TestRegistration 校验输入边界和跨站防护，注册成功只返回待审批，不应签发会话。
func TestRegistration(t *testing.T) {
	serve, id, p := sessionApp(t)
	logs := captureLogs(t)
	password := "SECRET_PASS1"
	// 每个用例独立声明原始输入和预期的 HTTP 状态。
	for _, tc := range []struct {
		username, password, confirm string
		cross                       bool
		want                        int
	}{
		{"demo", password, password, false, 200},
		{strings.Repeat("名", 64), strings.Repeat("x", 256), strings.Repeat("x", 256), false, 200},
		{"demo", password, "SECRET_PASS2", false, 400},
		{"demo", password, password, true, 403},
		{" demo", password, password, false, 400},
		{"a\nb", password, password, false, 400},
		{strings.Repeat("名", 65), password, password, false, 400},
		{"demo", "12345678901", "12345678901", false, 400},
		{"demo", strings.Repeat(" ", 12), strings.Repeat(" ", 12), false, 400},
		{"demo", strings.Repeat("x", 257), strings.Repeat("x", 257), false, 400},
	} {
		body, err := json.Marshal(registerBody{tc.username, tc.password, tc.confirm})
		if err != nil {
			t.Fatal(err)
		}
		req := authRequest("register", strings.TrimSuffix(string(body), "}")+","+captchaPayload+"}")
		if tc.cross {
			req.Header.Set("Sec-Fetch-Site", "cross-site")
		}
		w := httptest.NewRecorder()
		id.registrations = nil
		serve(w, req)
		if w.Code != tc.want || len(w.Header().Values("Set-Cookie")) != 0 || strings.Contains(w.Body.String(), "SECRET_") || strings.Contains(logs.String(), "SECRET_") {
			t.Fatalf("注册期望 %d，得到 %d，检查 Cookie 和凭据脱敏", tc.want, w.Code)
		}
		if w.Code == 200 {
			if len(id.registrations) != 1 || id.registrations[0].Username != tc.username || id.registrations[0].Password != tc.password || id.registrations[0].Source != "192.0.2.1" {
				t.Fatal("注册没有使用真实连接来源或未按契约转发凭证")
			}
			checkCaptchaSubmission(t, id.registrations[0].ChallengeId, id.registrations[0].Points)
			// 仅允许返回待审批状态，其他字段视为越权下发。
			var got struct {
				Code             int
				Message, TraceID string
				// 成功响应不包含身份、密码或令牌。
				Data struct{ PendingApproval bool }
			}
			decoder := json.NewDecoder(w.Body)
			decoder.DisallowUnknownFields()
			if err := decoder.Decode(&got); err != nil || got.Code != 0 || !got.Data.PendingApproval {
				t.Fatal("注册未返回待审批状态或包含额外字段")
			}
			checkTrace(t, got.TraceID)
		} else if len(id.registrations) != 0 {
			t.Fatal("无效注册请求调用了身份服务")
		}
	}
	if len(id.logins) != 0 || len(id.restores) != 0 || len(p.logins) != 0 {
		t.Fatal("注册不应触发登录、恢复或登录审计")
	}
}

// TestRegistrationErrors 验证重名、限流和异常请求都不泄露下游错误及凭证，不自动重试。
func TestRegistrationErrors(t *testing.T) {
	serve, id, _ := sessionApp(t)
	logs := captureLogs(t)
	// 所有 RPC 失败均应转换为 HTTP 业务错误。
	for rpc, code := range map[codes.Code]int{codes.AlreadyExists: 409, codes.ResourceExhausted: 429, codes.Internal: 500, codes.Unavailable: 503, codes.DeadlineExceeded: 504} {
		id.failure = grpcstatus.Error(rpc, "SECRET_INTERNAL")
		id.registrations = nil
		w := httptest.NewRecorder()
		serve(w, authRequest("register", `{"username":"demo","password":"SECRET_PASS1","confirmPassword":"SECRET_PASS1",`+captchaPayload+`}`))
		// 错误只应包含业务码和追踪信息，不得下发会话凭证。
		var got struct {
			Code    int
			TraceID string
		}
		if json.Unmarshal(w.Body.Bytes(), &got) != nil || got.Code != code || w.Code != code || len(id.registrations) != 1 || len(w.Header().Values("Set-Cookie")) != 0 || strings.Contains(w.Body.String(), "SECRET_") || strings.Contains(logs.String(), "SECRET_") {
			t.Fatalf("注册失败映射异常，期望 %d，实际 %d", code, w.Code)
		}
		checkTrace(t, got.TraceID)
	}
}
