package config

import (
	"slices"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"github.com/zeromicro/go-zero/core/conf"
)

// TestDeviceGrantLogPrivacy 只允许探活记录正文，随契约检查所有设备查询和目录维护方法。
func TestDeviceGrantLogPrivacy(t *testing.T) {
	var cfg Config
	conf.MustLoad("../../etc/device.yaml", &cfg)
	for _, method := range pb.Device_ServiceDesc.Methods {
		path := "/" + pb.Device_ServiceDesc.ServiceName + "/" + method.MethodName
		if method.MethodName != "Check" && !slices.Contains(cfg.Middlewares.StatConf.IgnoreContentMethods, path) {
			t.Errorf("%s 未关闭请求正文日志", path)
		}
	}
}
