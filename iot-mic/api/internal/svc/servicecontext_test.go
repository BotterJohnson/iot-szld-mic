package svc

import (
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/config"
)

// TestSensitiveClients 强制从启用状态检查配置，避免默认零值掩盖内容泄漏。
func TestSensitiveClients(t *testing.T) {
	var c config.Config
	c.Identity.Middlewares.Duration = true
	c.Platform.Middlewares.Duration = true
	c.Device.Middlewares.Duration = true
	c.Rhythm.Middlewares.Duration = true
	c.Integration.Middlewares.Duration = true
	protectClients(&c)
	if c.Identity.Middlewares.Duration || c.Platform.Middlewares.Duration || c.Device.Middlewares.Duration ||
		c.Rhythm.Middlewares.Duration || c.Integration.Middlewares.Duration {
		t.Fatal("管理端敏感 RPC 仍会在慢调用或失败时输出请求内容")
	}
}
