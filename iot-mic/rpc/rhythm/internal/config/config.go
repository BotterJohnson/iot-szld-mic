package config

import "github.com/zeromicro/go-zero/zrpc"

// Config 为引用校验和实际设备操作配置内部客户端。
type Config struct {
	zrpc.RpcServerConf
	Device   zrpc.RpcClientConf
	Platform zrpc.RpcClientConf
}
