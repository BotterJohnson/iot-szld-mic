package main

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/config"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/admin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/zeromicro/go-zero/rest"
)

// adminRead 表示只有路径和查询参数的管理请求。
type adminRead struct {
	Id      string `path:"id"`
	Client  string `form:"client"`
	Enabled *bool  `form:"enabled,optional"`
	Page    int32  `form:"page,default=1"`
}

// adminRequest 仅向进程内网关注入带伪造主体头的测试请求。
func adminRequest(app *rest.Serverless, method, path, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Authorization", "Bearer SECRET_ACCESS")
	r.Header.Set("X-Actor-ID", "42")
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	app.Serve(w, r)
	return w
}

// TestAdminQuery 核验权限逐次生效、固定动作、可信主体以及缺省和显式零值的区分。
func TestAdminQuery(t *testing.T) {
	p := &identity.Profile{UserId: 9, Permissions: []string{"user.read", "other.read"}}
	id := &identityStub{session: &identity.SessionReply{Profile: p}}
	s := &svc.ServiceContext{Identity: id}
	// 管理查询测试保留正式 HTTP 中间件和错误处理。
	server := newGateway(testConfig(t), func(config.Config) *svc.ServiceContext { return s })
	var calls int
	// 只回显强类型的测试字段，用于检查解析和授权。
	read := func(ctx context.Context, actor int64, req *adminRead) (string, error) {
		calls++
		if actor != 9 || !admin.Allows(ctx, "other.read") || admin.Allows(ctx, "other.write") || req.Client != "web" || req.Page != 1 || req.Enabled == nil || *req.Enabled {
			return "", status.ErrBadRequest
		}
		return req.Id, nil
	}
	server.AddRoute(rest.Route{Method: "GET", Path: "/test/admin/:id", Handler: admin.Query(s, "user.read", []string{"client", "enabled", "page"}, read)})
	app := buildHTTP(t, server)
	logs := captureLogs(t)
	const path = "/test/admin/-7?client=web&enabled=false"
	w := adminRequest(app, "GET", path, "")
	var response status.Response[string]
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &response) != nil || response.Data != "-7" || response.TraceID == "" || len(id.actions) != 1 || id.actions[0].Action != "user.read" || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("查询状态或数据异常 %d %s", w.Code, w.Body.String())
	}
	for _, suffix := range []string{"&actorId=SECRET_QUERY", "&id=1", "&client=web", "&page=bad", "&page="} {
		if w := adminRequest(app, "GET", path+suffix, ""); w.Code != 400 {
			t.Errorf("非法查询 %q 未拒绝 %d", suffix, w.Code)
		}
	}
	if adminRequest(app, "GET", path, "SECRET_BODY").Code != 400 || adminRequest(app, "GET", strings.Replace(path, "-7", "+1", 1), "").Code != 400 {
		t.Fatal("接受了正文或非规范路径")
	}
	p.Permissions = nil
	if adminRequest(app, "GET", path, "").Code != 403 {
		t.Fatal("权限已撤销仍能访问")
	}
	id.failure = status.ErrUnavailable
	if adminRequest(app, "GET", path, "").Code != 503 || calls != 1 || strings.Contains(logs.String(), "SECRET_") {
		t.Fatal("授权不可用仍分派、重复调用或敏感信息被记录")
	}
}
