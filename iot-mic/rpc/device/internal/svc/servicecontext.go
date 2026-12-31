package svc

import (
	"database/sql"

	"github.com/BotterJohnson/iot-szld-mic/internal/errtrace"
	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/config"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/location"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	identitypb "github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"github.com/redis/go-redis/v9"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
)

// ServiceContext 为设备查询和目录维护共用同一设备服务连接池。
type ServiceContext struct {
	cache     *redis.Client
	Identity  identity.Identity
	Config    config.Config
	Devices   model.GrantDevices
	Catalog   model.Catalog
	DB        *sql.DB
	Locations *location.Service
}

// NewServiceContext 复用本机 V2 连接配置，探活时不查询业务库。
func NewServiceContext(c config.Config) *ServiceContext {
	db, err := localdev.OpenDB()
	if err != nil {
		panic("设备服务缺少本地数据库配置")
	}
	db.SetMaxOpenConns(12)
	if localdev.Docker() {
		c.Identity.Endpoints = []string{"identity:18101"}
	}
	c.Identity.Middlewares.Duration = false
	client := zrpc.MustNewClient(c.Identity, zrpc.WithDialOption(grpc.WithUnaryInterceptor(errtrace.UnaryClient(&identitypb.Identity_ServiceDesc))))
	return &ServiceContext{
		cache:     heartbeatCache(),
		Identity:  identity.NewIdentity(client),
		Config:    c,
		Devices:   model.GrantDevices{DB: db},
		Catalog:   model.Catalog{DB: db},
		DB:        db,
		Locations: location.New(db),
	}
}

// Close 在服务停止后释放设备服务的数据库连接池。
func (s *ServiceContext) Close() {
	if s.cache != nil {
		s.cache.Close()
	}
	s.DB.Close()
}
