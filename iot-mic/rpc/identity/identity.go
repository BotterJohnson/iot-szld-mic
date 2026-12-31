package main

import (
	"flag"
	"fmt"

	"github.com/BotterJohnson/iot-szld-mic/internal/errtrace"
	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/config"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/server"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/service"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "etc/identity.yaml", "the config file")

// main 启动身份服务并在 RPC 停止后释放连接池。
func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)
	localdev.ConfigureRPC(&c.RpcServerConf)
	ctx := svc.NewServiceContext(c)
	defer ctx.Close()

	// 注册身份服务，开发及测试模式保留反射。
	s := errtrace.MustNewServer(c.RpcServerConf, &pb.Identity_ServiceDesc, func(grpcServer *grpc.Server) {
		pb.RegisterIdentityServer(grpcServer, server.NewIdentityServer(ctx))

		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})
	defer s.Stop()

	fmt.Printf("Starting rpc server at %s...\n", c.ListenOn)
	s.Start()
}
