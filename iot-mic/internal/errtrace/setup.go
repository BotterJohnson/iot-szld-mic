package errtrace

import (
	"slices"

	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	health "google.golang.org/grpc/health/grpc_health_v1"
)

// ProtectServer 将当前服务和标准健康检查的全部一元方法加入内容屏蔽清单，保留原有指标与慢调用统计。
func ProtectServer(c *zrpc.RpcServerConf, desc *grpc.ServiceDesc) {
	methods := c.Middlewares.StatConf.IgnoreContentMethods
	for _, service := range []*grpc.ServiceDesc{desc, &health.Health_ServiceDesc} {
		for _, method := range service.Methods {
			name := "/" + service.ServiceName + "/" + method.MethodName
			if !slices.Contains(methods, name) {
				methods = append(methods, name)
			}
		}
	}
	c.Middlewares.StatConf.IgnoreContentMethods = methods
}

// MustNewServer 先保护统计日志，再在框架链内注册业务诊断，保留认证、追踪及超时。
func MustNewServer(c zrpc.RpcServerConf, desc *grpc.ServiceDesc, register func(*grpc.Server)) *zrpc.RpcServer {
	ProtectServer(&c, desc)
	server := zrpc.MustNewServer(c, register)
	server.AddUnaryInterceptors(UnaryServer(desc))
	return server
}
