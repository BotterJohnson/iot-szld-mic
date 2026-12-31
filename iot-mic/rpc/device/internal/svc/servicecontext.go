package svc

import (
	"database/sql"

	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/config"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
)

// ServiceContext 持有设备 RPC 的配置和只读授权查询依赖。
type ServiceContext struct {
	Config  config.Config
	Devices model.GrantDevices
	db      *sql.DB
}

// NewServiceContext 复用本机 V2 连接配置，探活时不查询业务库。
func NewServiceContext(c config.Config) *ServiceContext {
	db, err := localdev.OpenDB()
	if err != nil {
		panic("设备服务缺少本地数据库配置")
	}
	db.SetMaxOpenConns(12)
	return &ServiceContext{
		Config:  c,
		Devices: model.GrantDevices{DB: db},
		db:      db,
	}
}

// Close 在服务停止后释放设备服务的数据库连接池。
func (s *ServiceContext) Close() {
	s.db.Close()
}
