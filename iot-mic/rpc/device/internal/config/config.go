package config

import "github.com/zeromicro/go-zero/zrpc"

// Config 设备服务及执行前复核权限的身份服务连接配置。
type Config struct {
	zrpc.RpcServerConf
	Identity zrpc.RpcClientConf
}
