package main

import (
	"context"
	"flag"
	"fmt"

	"github.com/BotterJohnson/iot-szld-mic/internal/errtrace"
	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/config"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/logic"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/server"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/service"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "etc/device.yaml", "the config file")

// main 启动设备 RPC，退出时先停止接入请求再释放连接。
func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)
	localdev.ConfigureRPC(&c.RpcServerConf)
	ctx := svc.NewServiceContext(c)
	defer ctx.Close()
	// 关闭时先通知定位调度退出，未配置渠道或未启用时不发起调用。
	runner, cancel := context.WithCancel(context.Background())
	defer cancel()
	go ctx.Locations.Run(runner)
	go logic.RunSampleCleanup(runner, ctx)

	// 注册设备服务，仅在本地开发和测试模式开放反射。
	s := errtrace.MustNewServer(c.RpcServerConf, &pb.Device_ServiceDesc, func(grpcServer *grpc.Server) {
		pb.RegisterDeviceServer(grpcServer, server.NewDeviceServer(ctx))

		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})
	defer s.Stop()

	fmt.Printf("Starting rpc server at %s...\n", c.ListenOn)
	s.Start()
}
