// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package config

import (
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	rest.RestConf
	InternalDocs bool
	OpenDocs     bool
	Identity     zrpc.RpcClientConf
	Device       zrpc.RpcClientConf
	Rhythm       zrpc.RpcClientConf
	Platform     zrpc.RpcClientConf
	Integration  zrpc.RpcClientConf
}
