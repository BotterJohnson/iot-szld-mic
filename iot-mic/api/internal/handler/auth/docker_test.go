package auth_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler/auth"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// TestDockerOrigin 在恢复会话入口用缺失 Cookie 的 401 判断是否通过来源校验，全程不发起 RPC。
func TestDockerOrigin(t *testing.T) {
	httpx.SetErrorHandlerCtx(status.Error)
	defer httpx.SetErrorHandlerCtx(nil)
	const nat = "172.18.0.1"
	for _, tc := range []struct {
		name, mode, flag, trusted, peer, host, origin, site string
		want                                                int
	}{
		{"本机回环", "dev", "", "", "127.0.0.1", "localhost", "http://localhost", "same-origin", 401},
		{"已确认的容器对端", "dev", "1", nat, nat, "localhost", "http://localhost", "same-origin", 401},
		{"非开发模式", "pro", "1", nat, nat, "localhost", "", "", 403},
		{"未启用容器模式", "dev", "", nat, nat, "localhost", "", "", 403},
		{"未指定对端", "dev", "1", "", nat, "localhost", "", "", 403},
		{"同网段伪造转发头", "dev", "1", nat, "172.18.0.2", "localhost", "", "", 403},
		{"公网对端", "dev", "1", "192.0.2.1", "192.0.2.1", "localhost", "", "", 403},
		{"网段", "dev", "1", "172.18.0.0/16", nat, "localhost", "", "", 403},
		{"非回环域名", "dev", "1", nat, nat, "example.invalid", "", "", 403},
		{"不同源", "dev", "1", nat, nat, "localhost", "http://example.invalid", "", 403},
		{"跨站", "dev", "1", nat, nat, "localhost", "", "cross-site", 403},
	} {
		t.Setenv("IOT_DOCKER_DEV", tc.flag)
		t.Setenv("IOT_DOCKER_HTTP_PEER", tc.trusted)
		ctx := &svc.ServiceContext{}
		ctx.Config.Mode = tc.mode
		req := httptest.NewRequest(http.MethodPost, "http://"+tc.host+"/api/v1/auth/restore", nil)
		req.RemoteAddr = tc.peer + ":23000"
		req.Header.Set("X-Forwarded-For", nat)
		req.Header.Set("X-Forwarded-Proto", "https")
		if tc.origin != "" {
			req.Header.Set("Origin", tc.origin)
		}
		if tc.site != "" {
			req.Header.Set("Sec-Fetch-Site", tc.site)
		}
		rec := httptest.NewRecorder()
		auth.RestoreHandler(ctx)(rec, req)
		if rec.Code != tc.want {
			t.Errorf("%s 期望 %d，实际 %d", tc.name, tc.want, rec.Code)
		}
	}
}
