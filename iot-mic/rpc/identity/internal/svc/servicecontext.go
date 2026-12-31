package svc

import "github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/config"

type ServiceContext struct {
	Config config.Config
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config: c,
	}
}
