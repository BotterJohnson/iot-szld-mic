package svc

import "github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/config"

type ServiceContext struct {
	Config config.Config
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config: c,
	}
}
