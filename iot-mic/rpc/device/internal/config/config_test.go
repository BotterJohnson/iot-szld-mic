package config

import (
	"slices"
	"testing"

	"github.com/zeromicro/go-zero/core/conf"
)

// TestDeviceGrantLogPrivacy 禁止统计和慢调用日志记录查询词、授权范围及设备编号。
func TestDeviceGrantLogPrivacy(t *testing.T) {
	var cfg Config
	conf.MustLoad("../../etc/device.yaml", &cfg)
	for _, method := range []string{"SearchGrantDevices", "ValidateGrantTargets", "ListDevices", "GetDevice"} {
		if !slices.Contains(cfg.Middlewares.StatConf.IgnoreContentMethods, "/device.Device/"+method) {
			t.Errorf("%s 未关闭请求正文日志", method)
		}
	}
}
