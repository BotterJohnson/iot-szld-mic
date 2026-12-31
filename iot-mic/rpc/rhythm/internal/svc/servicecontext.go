package svc

import (
	"database/sql"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/internal/errtrace"
	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
	devicepb "github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	platformpb "github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/config"
	"github.com/redis/go-redis/v9"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
)

// ServiceContext 仅持有律动数据库连接和受信的设备、媒体客户端，Redis 不作为发布依据。
type ServiceContext struct {
	Config   config.Config
	DB       *sql.DB
	Cache    *redis.Client
	Device   device.Device
	Platform platform.Platform
}

// NewServiceContext 在 Docker 和本机复用相同的内部契约和请求追踪。
func NewServiceContext(c config.Config) *ServiceContext {
	db, err := localdev.OpenDB()
	if err != nil {
		panic("律动服务缺少本地数据库配置")
	}
	db.SetMaxOpenConns(12)
	if localdev.Docker() {
		c.Device.Endpoints = []string{"device:18102"}
		c.Platform.Endpoints = []string{"platform:18104"}
	}
	// 禁止内部依赖记录请求原文，沿用上游追踪号。
	client := func(cfg zrpc.RpcClientConf, desc *grpc.ServiceDesc) zrpc.Client {
		cfg.Middlewares.Duration = false
		return zrpc.MustNewClient(cfg, zrpc.WithDialOption(grpc.WithUnaryInterceptor(errtrace.UnaryClient(desc))))
	}
	s := &ServiceContext{Config: c, DB: db, Device: device.NewDevice(client(c.Device, &devicepb.Device_ServiceDesc)), Platform: platform.NewPlatform(client(c.Platform, &platformpb.Platform_ServiceDesc))}
	if secret, err := localdev.RedisPassword(); err == nil {
		s.Cache = redis.NewClient(&redis.Options{Addr: localdev.RedisAddress(), Password: secret, MaxRetries: -1, DialerRetries: 1, DialTimeout: 100 * time.Millisecond, ReadTimeout: 100 * time.Millisecond, WriteTimeout: 100 * time.Millisecond, ContextTimeoutEnabled: true})
	}
	return s
}

// Close 释放服务级连接池。
func (s *ServiceContext) Close() {
	if s.Cache != nil {
		s.Cache.Close()
	}
	if s.DB != nil {
		s.DB.Close()
	}
}
