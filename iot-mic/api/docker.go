package main

import (
	"strings"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/config"
	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/zeromicro/go-zero/core/service"
)

// configureDocker 开发容器内用 Compose 服务名直连 RPC，端口和调用策略沿用同一份 YAML。
func configureDocker(c *config.Config) {
	if !localdev.Docker() || c.Mode != service.DevMode {
		return
	}
	c.Host, c.DevServer.Host = "0.0.0.0", "0.0.0.0"
	for _, target := range []struct {
		name      string
		endpoints []string
	}{
		{"identity", c.Identity.Endpoints},
		{"device", c.Device.Endpoints},
		{"rhythm", c.Rhythm.Endpoints},
		{"platform", c.Platform.Endpoints},
		{"integration", c.Integration.Endpoints},
	} {
		for i, address := range target.endpoints {
			target.endpoints[i] = strings.Replace(address, "127.0.0.1:", target.name+":", 1)
		}
	}
}
