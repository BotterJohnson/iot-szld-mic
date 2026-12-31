package main

import (
	"context"
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/config"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
	"google.golang.org/grpc"
)

// observeClient 记录网关实际授予的审计筛选范围。
type observeClient struct {
	auditStub
	login *platform.PlatformLoginQuery
	ops   *platform.PlatformOperationQuery
}

// ListPlatformLogins 模拟下游返回脱敏来源，验证网关再次按权限裁剪。
func (c *observeClient) ListPlatformLogins(_ context.Context, in *platform.PlatformLoginQuery, _ ...grpc.CallOption) (*platform.PlatformLoginList, error) {
	c.login = in
	return &platform.PlatformLoginList{Total: 1, Items: []*platform.PlatformLoginItem{{Id: 9007199254740993, Client: "web", Result: "success", SourceNetwork: "192.0.2.0/24", UserId: in.UserId}}}, nil
}

// ListPlatformOperations 回显历史主键。
func (c *observeClient) ListPlatformOperations(_ context.Context, in *platform.PlatformOperationQuery, _ ...grpc.CallOption) (*platform.PlatformOperationList, error) {
	c.ops = in
	return &platform.PlatformOperationList{Total: 1, Items: []*platform.PlatformOperationItem{{Id: -1, Client: "mini", DeviceId: in.DeviceId, Result: "success", Action: "device.status", Summary: "变更字段 1 项"}}}, nil
}

// GetPlatformServices 模拟固定采集范围。
func (c *observeClient) GetPlatformServices(_ context.Context, in *platform.PlatformStatusQuery, _ ...grpc.CallOption) (*platform.PlatformServiceList, error) {
	out := &platform.PlatformServiceList{}
	for _, service := range []string{"gateway", "identity", "device", "rhythm", "platform", "integration"} {
		out.Items = append(out.Items, &platform.PlatformServiceItem{Service: service, State: "unknown"})
	}
	return out, nil
}

// TestPlatformObservationRoutes 真实路由逐次验证动作、分页、来源、查询边界和查询串脱敏。
func TestPlatformObservationRoutes(t *testing.T) {
	p := &identity.Profile{UserId: 9, Permissions: []string{"login_log.view"}}
	c := &observeClient{}
	// 身份和业务 RPC 为受控依赖。
	app := buildHTTP(t, newGateway(testConfig(t), func(cfg config.Config) *svc.ServiceContext {
		return &svc.ServiceContext{Config: cfg, Platform: c, Identity: &identityStub{session: &identity.SessionReply{Profile: p}}}
	}))
	logs := captureLogs(t)
	// 请求日志禁止包含查询原文。
	get := func(path string, want int) string {
		t.Helper()
		r := adminRequest(app, "GET", "/api/v1/platform/"+path, "")
		if r.Code != want {
			t.Fatalf("状态 %d 预期 %d", r.Code, want)
		}
		return r.Body.String()
	}
	get("audit/logins", 403)
	p.Permissions = []string{"platform_login.read"}
	got := get("audit/logins?userId=0&requestId=SECRET_AUDIT", 200)
	if c.login == nil || c.login.ActorId != 9 || c.login.UserId == nil || *c.login.UserId != 0 || c.login.PageSize != 20 || c.login.IncludeSource || strings.Contains(got, "192.0.2") || !strings.Contains(got, "9007199254740993") {
		t.Fatal("登录权限、主键或来源不符")
	}
	get("audit/logins?includeSource=true", 400)
	get("audit/logins?fromMs=20&untilMs=10", 400)
	get("audit/logins?page=1&page=2", 400)
	get("audit/logins?client=invalid", 400)
	get("audit/operations", 403)
	p.Permissions = append(p.Permissions, "login_log.view", "login_log.source", "platform_operation.read")
	if !strings.Contains(get("audit/logins", 200), "192.0.2.0/24") || !c.login.IncludeSource {
		t.Fatal("来源授权未生效")
	}
	get("audit/operations?deviceId=-2&client=mini&action=device.status", 200)
	if c.ops.GetDeviceId() != -2 || c.ops.Client != "mini" {
		t.Fatal("未传筛选条件")
	}
	get("services", 403)
	p.Permissions = []string{"platform_monitor.read"}
	get("services?query=SECRET_QUERY", 400)
	if !strings.Contains(get("services", 200), "unknown") || strings.Contains(logs.String(), "SECRET_") {
		t.Fatal("监控或日志边界")
	}
}
