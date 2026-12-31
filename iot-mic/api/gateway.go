// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package main

import (
	"flag"
	"fmt"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/docs"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/zeromicro/go-zero/rest/httpx"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/config"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "etc/gateway-api.yaml", "the config file")

// main 启动本地网关并注册两份互相隔离的文档。
func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	httpx.SetErrorHandlerCtx(status.Error)
	server := rest.MustNewServer(c.RestConf, rest.WithNotFoundHandler(docs.Handler(c.InternalDocs, c.OpenDocs)))
	defer server.Stop()

	ctx := svc.NewServiceContext(c)
	handler.RegisterHandlers(server, ctx)

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}
