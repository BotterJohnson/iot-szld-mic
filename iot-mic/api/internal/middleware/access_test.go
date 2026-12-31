package middleware_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/zeromicro/go-zero/rest/httpx"
	"go.opentelemetry.io/otel/trace"
)

// TestStatusWriter 验证审计和访问日志共用首个最终状态，保留刷新能力。
func TestStatusWriter(t *testing.T) {
	rec := httptest.NewRecorder()
	w := middleware.NewStatusWriter(rec)
	if w.Committed() || w.Status() != http.StatusOK || w.Unwrap() != rec {
		t.Fatal("未写入时应保留默认状态和原始响应")
	}
	w.WriteHeader(http.StatusForbidden)
	_, _ = w.Write([]byte("denied"))
	w.WriteHeader(http.StatusOK)
	if !w.Committed() || w.Status() != http.StatusForbidden || rec.Code != w.Status() || rec.Body.String() != "denied" {
		t.Fatal("后续写入改变了首次返回的状态或正文")
	}

	rec = httptest.NewRecorder()
	w = middleware.NewStatusWriter(rec)
	if err := http.NewResponseController(w).Flush(); err != nil || !rec.Flushed || !w.Committed() {
		t.Fatalf("刷新未按默认状态提交响应，错误 %v", err)
	}
}

// TestRequireBearer 验证异常凭证都在网关拒绝，不允许其他来源代替请求头。
func TestRequireBearer(t *testing.T) {
	httpx.SetErrorHandlerCtx(status.Error)
	defer httpx.SetErrorHandlerCtx(nil)
	// 缺失或格式错误的凭证不应送往授权服务。
	authorize := func(context.Context, string, string) (middleware.Principal, error) {
		t.Fatal("不应调用授权服务")
		return middleware.Principal{}, nil
	}
	// 即使请求自带角色，也不应跳过凭证校验。
	next := func(http.ResponseWriter, *http.Request) { t.Fatal("不应进入业务") }
	for i, headers := range [][]string{
		nil, {"Basic user"}, {"Bearer"}, {"Bearer "}, {"Bearer a", "Bearer b"},
		{"Bearer a,Bearer b"}, {"Bearer a b"}, {"Bearer\ta"}, {"Bearer =="}, {"Bearer a=b"},
	} {
		req := httptest.NewRequest(http.MethodGet, "/?token=marker", nil)
		req.Header.Set("X-Role", "admin")
		for _, h := range headers {
			req.Header.Add("Authorization", h)
		}
		rec := httptest.NewRecorder()
		var events []middleware.AuditEvent
		// 仅收集当前请求的拒绝事件。
		audit := func(event middleware.AuditEvent) { events = append(events, event) }
		middleware.Require("read", authorize, audit)(next)(rec, req)
		if rec.Code != 401 || rec.Header().Get("WWW-Authenticate") != "Bearer" {
			t.Fatalf("用例 %d 缺少 Bearer 认证质询或 401，实际 %d", i, rec.Code)
		}
		if len(events) != 1 || events[0].Status != 401 || events[0].ActorID != "" || events[0].Forwarded {
			t.Fatalf("用例 %d 拒绝审计异常 %+v", i, events)
		}
	}
}

// TestRequireDenied 验证授权配置、身份或权限不满足时一律拒绝，丢弃错误携带的主体。
func TestRequireDenied(t *testing.T) {
	httpx.SetErrorHandlerCtx(status.Error)
	defer httpx.SetErrorHandlerCtx(nil)
	// 用不同凭证和授权结果核对拒绝状态。
	for _, tc := range []struct {
		name, action, actor string
		err                 error
		want                int
	}{
		{"凭证失效", "read", "unchecked", status.ErrUnauthorized, 401},
		{"动作越权", "read", "unchecked", status.ErrForbidden, 403},
		{"权限故障", "read", "unchecked", errors.New("private-marker"), 503},
		{"权限超时", "read", "", context.DeadlineExceeded, 504},
		{"空主体", "read", " ", nil, 503},
		{"未配置动作", " ", "verified", nil, 403},
		{"未配置授权", "read", "", nil, 503},
		{"未配置审计", "read", "verified", nil, 503},
	} {
		// 单独验证响应和每个动作产生的事件。
		t.Run(tc.name, func(t *testing.T) {
			// 所有拒绝分支必须在业务处理前终止。
			next := func(http.ResponseWriter, *http.Request) { t.Fatal("拒绝后仍进入了业务") }
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header.Set("Authorization", "Bearer private-marker")
			req.Header.Set("X-User-ID", "forged")
			var events []middleware.AuditEvent
			// 收集拒绝结果，不读取请求数据。
			audit := func(event middleware.AuditEvent) { events = append(events, event) }
			// 模拟身份服务异常或缺少动作授权。
			authorize := func(context.Context, string, string) (middleware.Principal, error) {
				return middleware.Principal{ID: tc.actor}, tc.err
			}
			if tc.name == "未配置授权" {
				authorize = nil
			}
			if tc.name == "未配置审计" {
				audit = nil
			}
			rec := httptest.NewRecorder()
			middleware.Require(tc.action, authorize, audit)(next)(rec, req)
			if rec.Code != tc.want || strings.Contains(rec.Body.String(), "private-marker") {
				t.Fatalf("期望脱敏响应 %d，实际状态 %d", tc.want, rec.Code)
			}
			if rec.Code == 401 && rec.Header().Get("WWW-Authenticate") != "Bearer" {
				t.Fatal("失效凭证缺少认证质询")
			}
			if audit != nil && (len(events) != 1 || events[0].ActorID != "" || events[0].Forwarded || events[0].Status != tc.want) {
				t.Fatalf("拒绝审计异常 %+v", events)
			}
		})
	}
}

// TestRequireFailureAudit 区分参数拒绝、分派后失败及异常退出，三者都只记一条审计。
func TestRequireFailureAudit(t *testing.T) {
	ctx := trace.ContextWithSpanContext(t.Context(), trace.NewSpanContext(trace.SpanContextConfig{
		TraceID: trace.TraceID{1}, SpanID: trace.SpanID{2},
	}))
	req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/?signature=private", strings.NewReader("private-body"))
	req.Header.Set("Authorization", "Bearer private-token")
	// 此处只模拟授权成功，失败来自后续业务处理。
	authorize := func(context.Context, string, string) (middleware.Principal, error) {
		return middleware.Principal{ID: "verified"}, nil
	}
	for _, code := range []int{400, 503, 500} {
		var events []middleware.AuditEvent
		// 以完整事件比较校验字段白名单。
		audit := func(event middleware.AuditEvent) { events = append(events, event) }
		// 只有参数通过时才发起下游请求。
		next := func(w http.ResponseWriter, r *http.Request) {
			if code != 400 {
				middleware.MarkDispatch(r.Context(), "device")
			}
			if code == 500 {
				panic("private-panic")
			}
			w.WriteHeader(code)
		}
		// 由外层捕获异常，防止鉴权中间件吞掉错误。
		func() {
			// 验证只有异常路径触发恢复。
			defer func() {
				if p := recover(); (code == 500 && p != "private-panic") || (code != 500 && p != nil) {
					t.Error("异常未按预期透传")
				}
			}()
			middleware.Require("change", authorize, audit)(next)(httptest.NewRecorder(), req)
		}()
		want := middleware.AuditEvent{Action: "change", ActorID: "verified",
			Status: code, TraceID: "01000000000000000000000000000000"}
		if code != 400 {
			want.Forwarded, want.Target = true, "device"
		}
		if len(events) != 1 || events[0] != want {
			t.Errorf("状态 %d 审计不符 %+v", code, events)
		}
	}
}

// TestRequireIdentity 验证只有权限服务核准的主体可以进入业务，忽略自报身份和动作。
func TestRequireIdentity(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/?action=manage", nil)
	req.Header.Set("Authorization", "bEaReR  A.b-~_/+==")
	req.Header.Set("X-User-ID", "forged")
	req.Header.Set("X-Role", "admin")
	var events []middleware.AuditEvent
	var checked, called int
	// 按实际收到的动作和凭证检查授权边界。
	authorize := func(ctx context.Context, token, action string) (middleware.Principal, error) {
		checked++
		if token != "A.b-~_/+==" || action != "read" {
			t.Fatal("核验参数与受保护动作或凭证不一致")
		}
		return middleware.Principal{ID: "verified"}, nil
	}
	// 收集一次请求产生的全部事件。
	audit := func(event middleware.AuditEvent) { events = append(events, event) }
	// 检查下游只使用可信身份并返回显式状态。
	next := func(w http.ResponseWriter, r *http.Request) {
		called++
		if principal, ok := middleware.PrincipalFrom(r.Context()); !ok || principal.ID != "verified" {
			t.Fatal("下游未获得经核验的身份")
		}
		middleware.MarkDispatch(r.Context(), "device")
		w.WriteHeader(http.StatusNoContent)
	}
	rec := httptest.NewRecorder()
	middleware.Require("read", authorize, audit)(next)(rec, req)
	if checked != 1 || called != 1 || rec.Code != 204 || len(events) != 1 {
		t.Fatalf("授权 %d 次，业务 %d 次，响应 %d，审计 %d 条", checked, called, rec.Code, len(events))
	}
	if event := events[0]; event.ActorID != "verified" || event.Action != "read" || !event.Forwarded || event.Target != "device" || event.Status != 204 {
		t.Fatalf("成功审计不符合预期 %+v", event)
	}
}
