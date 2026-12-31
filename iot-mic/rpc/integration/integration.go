package main

import (
	"flag"
	"fmt"

	"github.com/BotterJohnson/iot-szld-mic/internal/errtrace"
	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/integration/internal/config"
	"github.com/BotterJohnson/iot-szld-mic/rpc/integration/internal/server"
	"github.com/BotterJohnson/iot-szld-mic/rpc/integration/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/integration/pb/pb"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/service"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "etc/integration.yaml", "the config file")

// main 在创建共享客户端和监听器之前应用开发容器地址。
func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)
	localdev.ConfigureRPC(&c.RpcServerConf)
	ctx := svc.NewServiceContext(c)

	// 注册 integration 契约，反射仅用于开发与测试。
	s := errtrace.MustNewServer(c.RpcServerConf, &pb.Integration_ServiceDesc, func(grpcServer *grpc.Server) {
		pb.RegisterIntegrationServer(grpcServer, server.NewIntegrationServer(ctx))

		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})
	defer s.Stop()

	fmt.Printf("Starting rpc server at %s...\n", c.ListenOn)
	s.Start()
}
