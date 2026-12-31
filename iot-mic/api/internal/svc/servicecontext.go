// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package svc

import (
	"context"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/config"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/BotterJohnson/iot-szld-mic/rpc/integration/integration"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/rhythm"
	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config      config.Config
	Identity    identity.Identity
	Device      device.Device
	Rhythm      rhythm.Rhythm
	Platform    platform.Platform
	Integration integration.Integration
}

// NewServiceContext 复用五个直连客户端，单个服务离线不阻止网关启动。
func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:      c,
		Identity:    identity.NewIdentity(zrpc.MustNewClient(c.Identity)),
		Device:      device.NewDevice(zrpc.MustNewClient(c.Device)),
		Rhythm:      rhythm.NewRhythm(zrpc.MustNewClient(c.Rhythm)),
		Platform:    platform.NewPlatform(zrpc.MustNewClient(c.Platform)),
		Integration: integration.NewIntegration(zrpc.MustNewClient(c.Integration)),
	}
}

// CheckIdentity 通过真实 RPC 探测 identity，只将可用状态交给 HTTP 层。
func (s *ServiceContext) CheckIdentity(ctx context.Context) bool {
	r, err := s.Identity.Check(ctx, &identity.CheckRequest{})
	return err == nil && r.GetReady()
}

// CheckDevice 通过真实 RPC 探测 device，只将可用状态交给 HTTP 层。
func (s *ServiceContext) CheckDevice(ctx context.Context) bool {
	r, err := s.Device.Check(ctx, &device.CheckRequest{})
	return err == nil && r.GetReady()
}

// CheckRhythm 通过真实 RPC 探测 rhythm，只将可用状态交给 HTTP 层。
func (s *ServiceContext) CheckRhythm(ctx context.Context) bool {
	r, err := s.Rhythm.Check(ctx, &rhythm.CheckRequest{})
	return err == nil && r.GetReady()
}

// CheckPlatform 通过真实 RPC 探测 platform，只将可用状态交给 HTTP 层。
func (s *ServiceContext) CheckPlatform(ctx context.Context) bool {
	r, err := s.Platform.Check(ctx, &platform.CheckRequest{})
	return err == nil && r.GetReady()
}

// CheckIntegration 通过真实 RPC 探测 integration，只将可用状态交给 HTTP 层。
func (s *ServiceContext) CheckIntegration(ctx context.Context) bool {
	r, err := s.Integration.Check(ctx, &integration.CheckRequest{})
	return err == nil && r.GetReady()
}
