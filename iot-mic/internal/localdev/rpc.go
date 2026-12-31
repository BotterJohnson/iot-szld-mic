package localdev

import (
	"strings"

	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/zrpc"
)

// ConfigureRPC 仅调整开发容器的回环监听地址。端口、指标开关和敏感日志过滤沿用原 YAML。
func ConfigureRPC(c *zrpc.RpcServerConf) {
	if Docker() && c.Mode == service.DevMode {
		c.ListenOn = strings.Replace(c.ListenOn, "127.0.0.1:", "0.0.0.0:", 1)
		c.DevServer.Host = "0.0.0.0"
	}
}
