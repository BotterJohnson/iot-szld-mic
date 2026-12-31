package main

import (
	"flag"
	"fmt"

	"github.com/BotterJohnson/iot-szld-mic/internal/errtrace"
	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/config"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/jobs"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/server"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/service"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "etc/platform.yaml", "the config file")

// main 启动平台服务，头像上传需为文件外的 RPC 消息字段保留空间。
func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)
	localdev.ConfigureRPC(&c.RpcServerConf)
	ctx := svc.NewServiceContext(c)

	// 注册平台契约，开发与测试环境额外启用反射。
	s := errtrace.MustNewServer(c.RpcServerConf, &pb.Platform_ServiceDesc, func(grpcServer *grpc.Server) {
		pb.RegisterPlatformServer(grpcServer, server.NewPlatformServer(ctx))

		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})
	s.AddOptions(grpc.MaxRecvMsgSize(6 << 20))
	defer s.Stop()

	fmt.Printf("Starting rpc server at %s...\n", c.ListenOn)
	// 平台持有调度循环，随 RPC 主程序退出停止领取并等待正在执行的尝试。
	stopJobs := jobs.Start(ctx)
	defer stopJobs()
	s.Start()
}
