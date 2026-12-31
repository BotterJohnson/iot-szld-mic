package main

import (
	"flag"
	"fmt"

	"github.com/BotterJohnson/iot-szld-mic/rpc/integration/internal/config"
	"github.com/BotterJohnson/iot-szld-mic/rpc/integration/internal/server"
	"github.com/BotterJohnson/iot-szld-mic/rpc/integration/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/integration/pb/pb"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "etc/integration.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)
	ctx := svc.NewServiceContext(c)

	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		pb.RegisterIntegrationServer(grpcServer, server.NewIntegrationServer(ctx))

		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})
	defer s.Stop()

	fmt.Printf("Starting rpc server at %s...\n", c.ListenOn)
	s.Start()
}
