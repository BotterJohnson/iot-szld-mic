package config

import (
	"slices"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
	"github.com/zeromicro/go-zero/core/conf"
)

// TestRhythmGrantLogPrivacy 只允许探活记录正文，随契约检查所有律动方法。
func TestRhythmGrantLogPrivacy(t *testing.T) {
	var cfg Config
	conf.MustLoad("../../etc/rhythm.yaml", &cfg)
	for _, method := range pb.Rhythm_ServiceDesc.Methods {
		path := "/" + pb.Rhythm_ServiceDesc.ServiceName + "/" + method.MethodName
		if method.MethodName != "Check" && !slices.Contains(cfg.Middlewares.StatConf.IgnoreContentMethods, path) {
			t.Errorf("%s 未关闭请求正文日志", path)
		}
	}
}
