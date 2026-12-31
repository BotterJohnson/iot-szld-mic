package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/config"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest"
)

// captureLogs 收集框架和应用共用的日志输出，串行测试结束时恢复原写入器。
func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	old := logx.Reset()
	logx.SetWriter(logx.NewWriter(&buf))
	// 还原进程级写入器，防止其他测试误用本次缓冲区。
	t.Cleanup(func() { logx.SetWriter(old) })
	return &buf
}

// TestGatewayTracePathPrivacy 已匹配与兜底路由传给框架的路径都必须脱敏，业务仍能精确校验原始请求。
func TestGatewayTracePathPrivacy(t *testing.T) {
	logs := captureLogs(t)
	for _, route := range []string{"/media/avatars/:token", "/fallback"} {
		path := avatarPath
		if route == "/fallback" {
			path += "/%61?token=SECRET_QUERY"
		}
		req := httptest.NewRequest("GET", path, nil)
		w := httptest.NewRecorder()
		// 业务接收原路径及查询串，编码别名不得被掩盖。
		serve := restoreRequest(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.RequestURI() != path || r.RequestURI != path {
				t.Error("业务层未恢复原始路径和查询")
			}
			w.WriteHeader(http.StatusNoContent)
		})
		// go-zero 兜底追踪会用 URL.Path 命名，熔断和限流日志则使用 RequestURI。
		framework := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != route || r.URL.RequestURI() != route || r.RequestURI != route {
				t.Error("追踪中间件可见原始请求路径或查询")
			}
			serve(w, r)
		})
		protectRequest(route, framework).ServeHTTP(w, req)
		if w.Code != 204 || req.URL.RequestURI() != path || strings.Contains(logs.String(), avatarToken) || strings.Contains(logs.String(), "SECRET_") {
			t.Fatal("原始请求被修改或日志泄露头像令牌")
		}
	}
}

// TestGatewayTimeoutTrace 外层超时应使用真实的最终状态，业务晚返回不能追加另一条访问记录。
func TestGatewayTimeoutTrace(t *testing.T) {
	c := testConfig(t)
	c.Timeout = 30
	// 超时模拟请求不需要下游服务。
	server := newGateway(c, func(config.Config) *svc.ServiceContext { return &svc.ServiceContext{} })
	release := make(chan struct{})
	defer close(release)
	// 持有业务处理直到网关已经返回，保证超时时业务 goroutine 仍在运行。
	server.AddRoute(rest.Route{Method: "GET", Path: "/deadline", Handler: func(http.ResponseWriter, *http.Request) { <-release }})
	app := buildHTTP(t, server)
	logs := captureLogs(t)
	w := httptest.NewRecorder()
	app.Serve(w, httptest.NewRequest("GET", "/deadline?token=SECRET_QUERY", nil))
	var response struct{ TraceID string }
	if w.Code != 504 || json.Unmarshal(w.Body.Bytes(), &response) != nil || strings.Count(logs.String(), "http_access") != 1 || !strings.Contains(logs.String(), response.TraceID) || !strings.Contains(logs.String(), "gateway_timeout") || strings.Contains(logs.String(), "SECRET_") {
		t.Fatalf("超时访问状态或追踪记录异常，HTTP %d", w.Code)
	}
	checkTrace(t, response.TraceID)
}

// TestAccessLogSecrets 核对成功、拒绝和失败时的框架及应用日志，包含默认中间件提前终止的情况。
func TestAccessLogSecrets(t *testing.T) {
	var p probes
	p[4].state.Store(disconnected)
	app := buildHTTP(t, testGateway(t, &p))
	logs := captureLogs(t)
	// 覆盖正常、故障、未命中及框架超限场景。
	for _, tc := range []struct {
		path string
		code int
	}{
		{"/health/live", 200}, {"/open/v1/health", 503}, {"/missing", 404}, {"/health/ready", 413},
	} {
		logs.Reset()
		req := httptest.NewRequest("GET", tc.path+"?signature=SECRET_QUERY", strings.NewReader("password=SECRET_BODY"))
		req.Header.Set("Authorization", "Bearer SECRET_TOKEN")
		req.Header.Set("User-Agent", "SECRET_AGENT")
		req.Header.Set("X-Forwarded-For", "SECRET_FORWARDED")
		if tc.code == 413 {
			req.ContentLength = 2 << 20
		}
		w := httptest.NewRecorder()
		app.Serve(w, req)
		if w.Code != tc.code {
			t.Fatalf("%s 返回 %d", tc.path, w.Code)
		}
		// 框架在进入业务前拒绝的请求也必须有唯一访问记录，追踪号只从响应核对。
		traceParts := strings.Split(w.Header().Get("Traceparent"), "-")
		if len(traceParts) != 4 || strings.Count(logs.String(), "http_access") != 1 || !strings.Contains(logs.String(), traceParts[1]) {
			t.Fatalf("%s 的访问记录缺少响应追踪号或重复", tc.path)
		}
		checkTrace(t, traceParts[1])
		if tc.code == 413 && !strings.Contains(logs.String(), "gateway_too_large") {
			t.Fatal("请求提前拒绝未记录原因")
		}
		for _, marker := range []string{"SECRET_QUERY", "SECRET_BODY", "SECRET_TOKEN", "SECRET_AGENT", "SECRET_FORWARDED", "private-service.invalid"} {
			if strings.Contains(logs.String(), marker) || strings.Contains(w.Body.String(), marker) {
				t.Errorf("%d 泄漏 %s", tc.code, marker)
			}
		}
		if tc.code == 200 || tc.code == 503 {
			// 核对客户端和访问日志看到同一个追踪标识。
			var got struct{ TraceID string }
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			checkTrace(t, got.TraceID)
			if !strings.Contains(logs.String(), got.TraceID) || !strings.Contains(logs.String(), tc.path) {
				t.Errorf("%d 日志缺少路由或追踪号", tc.code)
			}
		}
	}
}

// TestGatewayCommittedPanic 已提交的响应保持原状态和正文，日志不包含异常原文。
func TestGatewayCommittedPanic(t *testing.T) {
	server := testGateway(t, &probes{})
	// 模拟写出之后再发生业务异常，拦截器不得二次写入。
	server.AddRoute(rest.Route{Method: "GET", Path: "/committed", Handler: func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte("OK"))
		panic("SECRET_PANIC")
	}})
	app := buildHTTP(t, server)
	logs := captureLogs(t)
	w := httptest.NewRecorder()
	app.Serve(w, httptest.NewRequest("GET", "/committed", nil))
	if w.Code != 202 || w.Body.String() != "OK" || !strings.Contains(logs.String(), "gateway_panic") || strings.Count(logs.String(), "http_access") != 1 || strings.Contains(logs.String(), "SECRET_") {
		t.Fatal("异常恢复重复写响应或未安全记录真实结果")
	}
}

// TestGatewayPanic 业务异常不得以明文记录，调用方应收到带追踪号的统一错误。
func TestGatewayPanic(t *testing.T) {
	server := testGateway(t, &probes{})
	// 用未提交的响应触发异常，检查恢复链的安全输出。
	server.AddRoute(rest.Route{Method: "POST", Path: "/panic", Handler: func(_ http.ResponseWriter, r *http.Request) {
		_, _ = io.ReadAll(r.Body)
		panic("SECRET_PANIC")
	}})
	app := buildHTTP(t, server)
	logs := captureLogs(t)
	w := httptest.NewRecorder()
	app.Serve(w, httptest.NewRequest("POST", "/panic", strings.NewReader("password=SECRET_BODY")))
	if strings.Contains(logs.String(), "SECRET_BODY") {
		t.Error("异常日志转储了已读取的请求体")
	}
	if w.Code != 500 || strings.Contains(logs.String(), "SECRET_PANIC") || strings.Contains(w.Body.String(), "SECRET_PANIC") {
		t.Errorf("异常未安全处理，HTTP %d", w.Code)
	}
	// 仅检查异常恢复响应的错误码与追踪标识。
	var got struct {
		TraceID string
		Code    int
	}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || got.Code != 500 {
		t.Fatalf("期望统一 500 响应，得到 %q", w.Body)
	}
	checkTrace(t, got.TraceID)
}
