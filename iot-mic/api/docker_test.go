package main

import (
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/config"
	"github.com/zeromicro/go-zero/core/conf"
)

// TestDockerGateway 从实际 YAML 验证网关与指标监听端口、五个客户端地址及调用策略。
func TestDockerGateway(t *testing.T) {
	for _, flag := range []string{"", "1"} {
		t.Setenv("IOT_DOCKER_DEV", flag)
		var c config.Config
		if err := conf.Load("etc/gateway-api.yaml", &c); err != nil {
			t.Fatal("网关配置读取失败")
		}
		configureDocker(&c)
		host := "127.0.0.1"
		want := []string{"127.0.0.1:18101", "127.0.0.1:18102", "127.0.0.1:18103", "127.0.0.1:18104", "127.0.0.1:18105"}
		if flag == "1" {
			host = "0.0.0.0"
			want = []string{"identity:18101", "device:18102", "rhythm:18103", "platform:18104", "integration:18105"}
		}
		if c.Host != host || c.DevServer.Host != host || c.Port != 18080 || c.DevServer.Port != 19100 {
			t.Fatal("监听地址与开发环境不一致")
		}
		for i, addresses := range [][]string{c.Identity.Endpoints, c.Device.Endpoints, c.Rhythm.Endpoints, c.Platform.Endpoints, c.Integration.Endpoints} {
			if len(addresses) != 1 || addresses[0] != want[i] {
				t.Fatalf("第 %d 个 RPC 目标不符", i+1)
			}
		}
		if c.Timeout != 3500 || c.Identity.Timeout != 1000 || !c.Identity.NonBlock {
			t.Fatal("影响了既有超时或非阻塞配置")
		}
	}
}
