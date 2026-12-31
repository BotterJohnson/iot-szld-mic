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

	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// verifyIdentity 模拟身份服务校验固定动作和虚构凭证，不信任请求中的账号标识。
func verifyIdentity(_ context.Context, token, action string) (middleware.Principal, error) {
	switch token {
	case "SECRET_SESSION":
		if action == "device.read" || action == "device.rename" {
			return middleware.Principal{ID: "operator"}, nil
		}
		return middleware.Principal{}, status.ErrForbidden
	case "no-permission":
		return middleware.Principal{}, status.ErrForbidden
	case "offline":
		return middleware.Principal{}, status.ErrUnavailable
	default:
		return middleware.Principal{}, status.ErrUnauthorized
	}
}

// deviceQuery 为测试中的设备查询保留主体和原始编号。
type deviceQuery struct{ ActorID, SN string }

// deviceView 只暴露获准查看的设备字段。
type deviceView struct {
	Name string `json:"name"`
}

// deviceStub 模拟下游拒绝、超时及取消并记录实际调用。
type deviceStub struct {
	calls   []deviceQuery
	failure error
	cancel  context.CancelFunc
}

// lookup 模拟设备服务收到已核验身份和原始序列号后进行资源授权、等待或返回可见字段。
func (s *deviceStub) lookup(ctx context.Context, input deviceQuery) (deviceView, error) {
	s.calls = append(s.calls, input)
	if _, ok := ctx.Deadline(); !ok {
		return deviceView{}, errors.New("缺少请求时限")
	}
	if s.cancel != nil {
		s.cancel()
		return deviceView{}, ctx.Err()
	}
	if errors.Is(s.failure, context.DeadlineExceeded) {
		<-ctx.Done()
		return deviceView{}, ctx.Err()
	}
	return deviceView{Name: "公开名称"}, s.failure
}

// queryHandler 仅供测试，按 SN 查询并向强类型替身传递上游时限和可信身份。
func (s *deviceStub) queryHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	principal, ok := middleware.PrincipalFrom(ctx)
	sn, present, err := request.QueryString(r, "sn")
	if !ok || !present || sn == "" || err != nil {
		httpx.ErrorCtx(ctx, w, status.ErrBadRequest)
		return
	}
	rpc, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
	defer cancel()
	middleware.MarkDispatch(ctx, "device")
	data, err := s.lookup(rpc, deviceQuery{principal.ID, sn})
	if err != nil {
		httpx.ErrorCtx(ctx, w, err)
		return
	}
	httpx.OkJsonCtx(ctx, w, status.Success(ctx, data))
}

// TestProtectedQuery 用同一条进程内处理链校验凭证、参数、资源拒绝、故障与审计。
func TestProtectedQuery(t *testing.T) {
	server := testGateway(t, &probes{})
	var stub deviceStub
	var events []middleware.AuditEvent
	// 审计只接收可信主体和固定动作结果。
	audit := func(e middleware.AuditEvent) { events = append(events, e) }
	protected := middleware.Require("device.read", verifyIdentity, audit)
	server.AddRoute(rest.Route{Method: "GET", Path: "/test/devices", Handler: protected(stub.queryHandler)})
	app := buildHTTP(t, server)
	logs := captureLogs(t)
	// 固定期望的业务调用次数及审计主体，区分网关拒绝和下游拒绝。
	for _, tc := range []struct {
		token, query    string
		failure         error
		httpCode, calls int
		actor           string
	}{
		{"SECRET_SESSION", "sn=000123", nil, 200, 1, "operator"},
		{"expired", "sn=000123", nil, 401, 0, ""},
		{"no-permission", "sn=000123", nil, 403, 0, ""},
		{"offline", "sn=000123", nil, 503, 0, ""},
		{"SECRET_SESSION", "sn=000123&sn=123", nil, 400, 0, "operator"},
		{"SECRET_SESSION", "sn=000123", status.ErrForbidden, 403, 1, "operator"},
		{"SECRET_SESSION", "sn=000123", status.ErrUnavailable, 503, 1, "operator"},
		{"SECRET_SESSION", "sn=000123", context.DeadlineExceeded, 504, 1, "operator"},
	} {
		stub = deviceStub{failure: tc.failure}
		events = nil
		req := httptest.NewRequest("GET", "/test/devices?"+tc.query, nil)
		req.Header.Set("Authorization", "Bearer "+tc.token)
		req.Header.Set("X-Actor-ID", "spoof")
		w := httptest.NewRecorder()
		app.Serve(w, req)
		var got status.Response[*deviceView]
		decoder := json.NewDecoder(strings.NewReader(w.Body.String()))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&got); err != nil || w.Code != tc.httpCode {
			t.Fatalf("期望 HTTP %d，得到 %d %s: %v", tc.httpCode, w.Code, w.Body, err)
		}
		checkTrace(t, got.TraceID)
		if w.Code == 200 {
			if got.Code != 0 || got.Message != "OK" || got.Data == nil || got.Data.Name != "公开名称" {
				t.Fatalf("返回字段错误 %s", w.Body)
			}
		} else if got.Code != w.Code || got.Data != nil || got.Message == "" {
			t.Fatalf("错误结构不符 %s", w.Body)
		}
		if len(stub.calls) != tc.calls || tc.calls == 1 && stub.calls[0] != (deviceQuery{"operator", "000123"}) {
			t.Fatalf("HTTP %d 期望 %d 次可信调用，得到 %+v", tc.httpCode, tc.calls, stub.calls)
		}
		target := ""
		if tc.calls == 1 {
			target = "device"
		}
		if len(events) != 1 || events[0].Action != "device.read" || events[0].ActorID != tc.actor || events[0].Forwarded != (tc.calls == 1) || events[0].Target != target || events[0].Status != w.Code || events[0].TraceID != got.TraceID {
			t.Fatalf("HTTP %d 审计不匹配 %+v", w.Code, events)
		}
		if !strings.Contains(logs.String(), got.TraceID) || strings.Contains(logs.String(), tc.token) || strings.Contains(logs.String(), "sn=000123") {
			t.Fatalf("HTTP %d 日志与追踪号不匹配或出现敏感信息", w.Code)
		}
	}
}

// renameRequest 是隔离测试中设备改名动作的唯一正文类型。
type renameRequest struct {
	SN   string `json:"sn"`
	Name string `json:"name"`
}

// TestUnknownWriteResult 仅模拟受保护写请求，设备替身接收后超时，不能自动发起第二次写入。
func TestUnknownWriteResult(t *testing.T) {
	server := testGateway(t, &probes{})
	var events []middleware.AuditEvent
	// 用响应追踪号关联写入操作和审计。
	audit := func(e middleware.AuditEvent) { events = append(events, e) }
	var writes []renameRequest
	// 模拟请求已经到达，但服务在期限内没有确认写入结果。
	rename := func(ctx context.Context, input renameRequest) error {
		writes = append(writes, input)
		<-ctx.Done()
		return ctx.Err()
	}
	// 只在测试内注册固定的重命名动作，不能通过正文选择其他操作。
	handle := func(w http.ResponseWriter, r *http.Request) {
		var input renameRequest
		if request.DecodeJSON(r, &input, 128) != nil || input.SN == "" || input.Name == "" {
			httpx.ErrorCtx(r.Context(), w, status.ErrBadRequest)
			return
		}
		rpc, cancel := context.WithTimeout(r.Context(), 20*time.Millisecond)
		defer cancel()
		middleware.MarkDispatch(r.Context(), "device")
		if err := rename(rpc, input); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, status.Success(r.Context(), struct{}{}))
	}
	protected := middleware.Require("device.rename", verifyIdentity, audit)
	server.AddRoute(rest.Route{Method: "POST", Path: "/test/devices", Handler: protected(handle)})
	app := buildHTTP(t, server)
	logs := captureLogs(t)
	const body = `{"sn":"000123","name":"SECRET_NAME"}`
	// 分别构造来源冲突、字段类型不符及大小超限。
	for _, tc := range []struct {
		query, payload string
		want           int
	}{
		{"?sn=123", body, 400},
		{"", `{"sn":123,"name":"SECRET_NAME"}`, 400},
		{"", body + strings.Repeat(" ", 128), 400},
		{"", body + strings.Repeat(" ", 1<<20), 413},
	} {
		events = nil
		req := httptest.NewRequest("POST", "/test/devices"+tc.query, strings.NewReader(tc.payload))
		req.Header.Set("Authorization", "Bearer SECRET_SESSION")
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		app.Serve(w, req)
		if w.Code != tc.want || len(writes) != 0 {
			t.Fatalf("无效写请求期望 %d，得到 %d，写入 %d 次", tc.want, w.Code, len(writes))
		}
		// 原生大小限制先于业务中间件执行，只有到达应用层的拒绝才生成动作审计。
		if tc.want == 413 {
			if len(events) != 0 {
				t.Fatalf("框架拒绝不应进入业务 %+v", events)
			}
		} else if len(events) != 1 || events[0].Forwarded || events[0].Target != "" || events[0].Status != 400 {
			t.Fatalf("参数拒绝被记为下游执行 %+v", events)
		}
	}
	events = nil
	req := httptest.NewRequest("POST", "/test/devices", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer SECRET_SESSION")
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	app.Serve(w, req)
	var got status.Response[*struct{}]
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || w.Code != 504 || got.Code != 504 || got.Data != nil {
		t.Fatalf("写入超时响应错误 %d %s", w.Code, w.Body)
	}
	checkTrace(t, got.TraceID)
	if len(writes) != 1 || writes[0] != (renameRequest{"000123", "SECRET_NAME"}) || len(events) != 1 || events[0].TraceID != got.TraceID || events[0].Status != 504 || events[0].Action != "device.rename" || !events[0].Forwarded || events[0].Target != "device" {
		t.Fatalf("写入 %d 次，审计 %+v", len(writes), events)
	}
	if !strings.Contains(logs.String(), got.TraceID) || strings.Contains(logs.String(), "SECRET_") {
		t.Fatal("写入超时日志缺追踪号或含明文")
	}
}

// TestQueryCancellation 设备替身收到调用再取消客户端，审计完成意味着下游已停止等待。
func TestQueryCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stub := deviceStub{cancel: cancel}
	done := make(chan middleware.AuditEvent, 1)
	// 取消时框架可能先于业务返回，使用审计事件同步调用记录。
	audit := func(e middleware.AuditEvent) { done <- e }
	server := testGateway(t, &probes{})
	protected := middleware.Require("device.read", verifyIdentity, audit)
	server.AddRoute(rest.Route{Method: "GET", Path: "/test/devices", Handler: protected(stub.queryHandler)})
	req := httptest.NewRequestWithContext(ctx, "GET", "/test/devices?sn=000123", nil)
	req.Header.Set("Authorization", "Bearer SECRET_SESSION")
	w := httptest.NewRecorder()
	buildHTTP(t, server).Serve(w, req)
	select {
	case event := <-done:
		if event.Status != 503 || len(stub.calls) != 1 || w.Code != 503 {
			t.Fatalf("取消后 HTTP %d，审计 %+v，调用 %d 次", w.Code, event, len(stub.calls))
		}
	case <-time.After(time.Second):
		t.Fatal("客户端取消后下游仍在等待")
	}
}
