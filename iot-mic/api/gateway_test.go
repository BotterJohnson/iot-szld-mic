package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/config"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/BotterJohnson/iot-szld-mic/rpc/integration/integration"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/rhythm"
	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
	"google.golang.org/grpc"
)

// 探活替身可模拟健康、断连或未就绪。
const (
	healthy int32 = iota
	disconnected
	notReady
)

// probe 以原子计数记录并发探活结果。
type probe struct {
	state atomic.Int32
	calls atomic.Int32
}

// checkClient 实现各服务对应类型的 Check 签名。
type checkClient[Req, Resp any] struct {
	probe *probe
	ready *Resp
}

// Check 按各自生成的签名模拟 RPC，区分连接失败和服务未就绪。
func (c checkClient[Req, Resp]) Check(context.Context, *Req, ...grpc.CallOption) (*Resp, error) {
	c.probe.calls.Add(1)
	switch c.probe.state.Load() {
	case disconnected:
		return nil, errors.New("dial private-service.invalid:1234 failed")
	case notReady:
		return new(Resp), nil
	default:
		return c.ready, nil
	}
}

// deviceProbeClient 只为探活提供设备服务，独立隔离管理动作。
type deviceProbeClient struct {
	device.Device
	checkClient checkClient[device.CheckRequest, device.CheckResponse]
}

// Check 将设备健康检查转交原有故障探针。
func (s *deviceProbeClient) Check(ctx context.Context, req *device.CheckRequest, opts ...grpc.CallOption) (*device.CheckResponse, error) {
	return s.checkClient.Check(ctx, req, opts...)
}

// rhythmProbeClient 隔离新增的律动业务动作，探活测试仍只依赖 Check。
type rhythmProbeClient struct {
	rhythm.Rhythm
	checkClient checkClient[rhythm.CheckRequest, rhythm.CheckResponse]
}

// Check 将律动探活交给原有可控探针。
func (s *rhythmProbeClient) Check(ctx context.Context, req *rhythm.CheckRequest, opts ...grpc.CallOption) (*rhythm.CheckResponse, error) {
	return s.checkClient.Check(ctx, req, opts...)
}

var services = [...]string{"identity", "device", "rhythm", "platform", "integration"}

// probes 按固定顺序对应五个 RPC 服务。
type probes [5]probe

// testGateway 保留框架默认中间件，仅使用本地追踪，不监听端口、不导出指标或连接真实服务。
func testGateway(t *testing.T, p *probes) *rest.Server {
	t.Helper()
	return testGatewayWithDocs(t, p, false, false)
}

// testGatewayWithDocs 按指定开关构建同一网关，用于交叉核验文档与生成路由。
func testGatewayWithDocs(t *testing.T, p *probes, internal, open bool) *rest.Server {
	t.Helper()
	c := testConfig(t)
	c.InternalDocs, c.OpenDocs = internal, open
	// 五个替身实现各自的生成接口，防止测试误连本地服务。
	return newGateway(c, func(c config.Config) *svc.ServiceContext {
		return &svc.ServiceContext{
			Config:      c,
			Identity:    &identityStub{checkClient: checkClient[identity.CheckRequest, identity.CheckResponse]{&p[0], &identity.CheckResponse{Ready: true}}},
			Device:      &deviceProbeClient{checkClient: checkClient[device.CheckRequest, device.CheckResponse]{&p[1], &device.CheckResponse{Ready: true}}},
			Rhythm:      &rhythmProbeClient{checkClient: checkClient[rhythm.CheckRequest, rhythm.CheckResponse]{&p[2], &rhythm.CheckResponse{Ready: true}}},
			Platform:    &platformStub{checkClient: checkClient[platform.CheckRequest, platform.CheckResponse]{&p[3], &platform.CheckResponse{Ready: true}}},
			Integration: checkClient[integration.CheckRequest, integration.CheckResponse]{&p[4], &integration.CheckResponse{Ready: true}},
		}
	})
}

// testConfig 为探活和登录链路提供同一份进程内隔离配置。
func testConfig(t *testing.T) config.Config {
	t.Helper()
	var c config.Config
	if err := conf.FillDefault(&c.RestConf); err != nil {
		t.Fatal(err)
	}
	c.Name, c.Mode, c.Timeout = "test-gateway", "test", 3500
	c.DevServer.Enabled = false
	c.Telemetry.Endpoint, c.MetricsUrl = "", ""
	return c
}

// buildHTTP 在所有路由注册后构建实际 HTTP 处理链，重复路由在此处直接失败。
func buildHTTP(t *testing.T, server *rest.Server) *rest.Serverless {
	t.Helper()
	app, err := rest.NewServerless(server)
	if err != nil {
		t.Fatal(err)
	}
	return app
}

// checkCalls 对每个服务独立计数，检测错误分发和多余的探测。
func (p *probes) checkCalls(t *testing.T, path string, want [5]int32) {
	t.Helper()
	for i, name := range services {
		if got := p[i].calls.Swap(0); got != want[i] {
			t.Fatalf("%s 调用 %s %d 次，期望 %d 次", path, name, got, want[i])
		}
	}
}

var traceFormat = regexp.MustCompile("^[a-fA-F0-9]{32}$")

// checkTrace 要求响应携带有效的非零追踪号。
func checkTrace(t *testing.T, id string) {
	t.Helper()
	if !traceFormat.MatchString(id) || id == strings.Repeat("0", 32) {
		t.Fatalf("无效 traceId %q", id)
	}
}

// checkHealth 独立核对四个必填字段，禁止附带服务地址、底层错误或其他未公开字段。
func checkHealth(t *testing.T, app *rest.Serverless, path string, want int) {
	t.Helper()
	w := httptest.NewRecorder()
	app.Serve(w, httptest.NewRequest(http.MethodGet, path, nil))
	// 区分缺少字段和字段值为零或 false 的探活响应。
	var got struct {
		Code    *int
		Message string
		Ready   *bool
		TraceID string
	}
	decode := json.NewDecoder(strings.NewReader(w.Body.String()))
	decode.DisallowUnknownFields()
	if err := decode.Decode(&got); err != nil || !json.Valid(w.Body.Bytes()) {
		t.Fatalf("%s 返回不合约定的 JSON %q: %v", path, w.Body, err)
	}
	code, msg := 0, "OK"
	if want == http.StatusServiceUnavailable {
		code, msg = 503, "服务暂不可用"
	}
	if w.Code != want || got.Code == nil || *got.Code != code || got.Message != msg || got.Ready == nil || *got.Ready != (want == 200) {
		t.Fatalf("%s 期望 HTTP %d，得到 %d %s", path, want, w.Code, w.Body)
	}
	checkTrace(t, got.TraceID)
}

// TestHealthRoutes 检查八条真实路由、五个独立故障和恢复，开放探活只依赖 integration。
func TestHealthRoutes(t *testing.T) {
	var p probes
	app := buildHTTP(t, testGateway(t, &p))
	for i := range p {
		p[i].state.Store(disconnected)
	}
	checkHealth(t, app, "/health/live", 200)
	p.checkCalls(t, "/health/live", [5]int32{})
	for i := range p {
		p[i].state.Store(healthy)
	}
	checkHealth(t, app, "/health/ready", 200)
	p.checkCalls(t, "/health/ready", [5]int32{1, 1, 1, 1, 1})

	for down := range services {
		p[down].state.Store(disconnected)
		for i, name := range services {
			path := "/health/services/" + name
			want := 200
			if i == down {
				want = 503
			}
			checkHealth(t, app, path, want)
			var expected [5]int32
			expected[i] = 1
			p.checkCalls(t, path, expected)
		}
		want := 200
		if services[down] == "integration" {
			want = 503
		}
		checkHealth(t, app, "/open/v1/health", want)
		p.checkCalls(t, "/open/v1/health", [5]int32{0, 0, 0, 0, 1})
		p[down].state.Store(healthy)
	}
	for i := range services {
		for _, state := range []int32{disconnected, notReady} {
			p[i].state.Store(state)
			checkHealth(t, app, "/health/ready", 503)
			p[i].state.Store(healthy)
			checkHealth(t, app, "/health/ready", 200)
		}
	}
	checkHealth(t, app, "/open/v1/health", 200)
}

// TestRejectedRoutes 验证未知路径和不支持的方法都不会触发下游探测。
func TestRejectedRoutes(t *testing.T) {
	var p probes
	app := buildHTTP(t, testGateway(t, &p))
	// 每种路由拒绝对应明确的请求方法、路径和状态码。
	for _, tc := range []struct {
		method, path string
		code         int
	}{
		{"GET", "/health/absent", 404}, {"POST", "/health/ready", 405},
	} {
		w := httptest.NewRecorder()
		app.Serve(w, httptest.NewRequest(tc.method, tc.path, nil))
		if w.Code != tc.code || tc.code == 405 && w.Header().Get("Allow") != "GET" {
			t.Fatalf("%s %s 返回 %d Allow=%q", tc.method, tc.path, w.Code, w.Header().Get("Allow"))
		}
		p.checkCalls(t, tc.path, [5]int32{})
	}
}
