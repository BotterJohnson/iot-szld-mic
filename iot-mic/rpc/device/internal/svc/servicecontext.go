package svc

import (
	"database/sql"

	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/config"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
)

// ServiceContext 为设备查询和目录维护共用同一设备服务连接池。
type ServiceContext struct {
	Config  config.Config
	Devices model.GrantDevices
	Catalog model.Catalog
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
		Catalog: model.Catalog{DB: db},
		db:      db,
	}
}

// Close 在服务停止后释放设备服务的数据库连接池。
func (s *ServiceContext) Close() {
	s.db.Close()
}
