package errtrace_test

import (
	"slices"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/internal/errtrace"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
	"github.com/zeromicro/go-zero/zrpc"
	health "google.golang.org/grpc/health/grpc_health_v1"
)

// TestProtectServer 新增方法无需逐个配置即可屏蔽请求体，认证、超时和原生指标保持启用。
func TestProtectServer(t *testing.T) {
	var c zrpc.RpcServerConf
	c.Auth, c.Health, c.Timeout = true, true, 2300
	m := &c.Middlewares
	m.Trace, m.Stat, m.Prometheus, m.Breaker, m.Recover = true, true, true, true, true
	m.StatConf.IgnoreContentMethods = []string{"/already.Excluded/Method"}
	errtrace.ProtectServer(&c, &pb.Platform_ServiceDesc)
	for _, method := range []string{"/already.Excluded/Method", pb.Platform_StoreAvatar_FullMethodName, pb.Platform_RecordOperation_FullMethodName, pb.Platform_Check_FullMethodName, health.Health_Check_FullMethodName, health.Health_List_FullMethodName} {
		if !slices.Contains(c.Middlewares.StatConf.IgnoreContentMethods, method) {
			t.Fatalf("未屏蔽 %s 请求体", method)
		}
	}
	if !c.Auth || !c.Health || c.Timeout != 2300 || !m.Trace || !m.Stat || !m.Prometheus || !m.Breaker || !m.Recover {
		t.Fatal("保护请求体时改动了原有服务能力")
	}
}
