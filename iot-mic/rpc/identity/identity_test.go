package main

import (
	"slices"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/config"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"github.com/zeromicro/go-zero/core/conf"
)

// TestCredentialsExcludedFromRPCLogs 防止默认统计拦截器把密码和会话凭据写入普通日志或慢日志。
func TestCredentialsExcludedFromRPCLogs(t *testing.T) {
	var c config.Config
	if err := conf.Load("etc/identity.yaml", &c); err != nil {
		t.Fatal(err)
	}
	for _, method := range pb.Identity_ServiceDesc.Methods {
		if method.MethodName != "Check" && !slices.Contains(c.Middlewares.StatConf.IgnoreContentMethods, "/identity.Identity/"+method.MethodName) {
			t.Fatalf("未保护 RPC 请求体 %s", method.MethodName)
		}
	}
}
