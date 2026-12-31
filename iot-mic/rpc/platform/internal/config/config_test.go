package config

import (
	"slices"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
	"github.com/zeromicro/go-zero/core/conf"
)

// TestAuditLogPrivacy 核对运行配置，防止常规和慢调用日志记录认证请求正文。
func TestAuditLogPrivacy(t *testing.T) {
	var cfg Config
	conf.MustLoad("../../etc/platform.yaml", &cfg)
	for _, rpc := range pb.Platform_ServiceDesc.Methods {
		method := rpc.MethodName
		if method == "Check" {
			continue
		}
		if !slices.Contains(cfg.Middlewares.StatConf.IgnoreContentMethods, "/platform.Platform/"+method) {
			t.Errorf("%s 未关闭请求正文日志", method)
		}
	}
}
