// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package svc

import (
	"context"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/config"
	"github.com/BotterJohnson/iot-szld-mic/internal/errtrace"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/device"
	devicepb "github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	identitypb "github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"github.com/BotterJohnson/iot-szld-mic/rpc/integration/integration"
	integrationpb "github.com/BotterJohnson/iot-szld-mic/rpc/integration/pb/pb"
	platformpb "github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
	rhythmpb "github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/rhythm"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
)

// PasswordCallTimeout 仅给 Argon2id 计算留出额外时间，低于身份服务的 2 秒上限。
// 调用仍受原 HTTP 上下文约束，给鉴权和审计保留时间。
func PasswordCallTimeout() grpc.CallOption {
	return zrpc.WithCallTimeout(1900 * time.Millisecond)
}

// ServiceContext 持有网关配置和五个共享 RPC 客户端。
type ServiceContext struct {
	Config      config.Config
	Identity    identity.Identity
	Device      device.Device
	Rhythm      rhythm.Rhythm
	Platform    platform.Platform
	Integration integration.Integration
}

// protectClients 配置管理端敏感服务的客户端日志。
func protectClients(c *config.Config) {
	// Duration 在失败或慢调用时会记录密码、令牌和设备资料，关闭内容日志，保留追踪、指标与超时。
	c.Identity.Middlewares.Duration = false
	c.Platform.Middlewares.Duration = false
	c.Device.Middlewares.Duration = false
	c.Rhythm.Middlewares.Duration = false
	c.Integration.Middlewares.Duration = false
}

// newClient 把安全日志置于熔断和超时之外，连未到达服务端的失败也能定位。
func newClient(c zrpc.RpcClientConf, desc *grpc.ServiceDesc) zrpc.Client {
	return zrpc.MustNewClient(c, zrpc.WithDialOption(grpc.WithUnaryInterceptor(errtrace.UnaryClient(desc))))
}

// NewServiceContext 复用五个直连客户端，单个服务离线不阻止网关启动。
func NewServiceContext(c config.Config) *ServiceContext {
	protectClients(&c)
	return &ServiceContext{
		Config:      c,
		Identity:    identity.NewIdentity(newClient(c.Identity, &identitypb.Identity_ServiceDesc)),
		Device:      device.NewDevice(newClient(c.Device, &devicepb.Device_ServiceDesc)),
		Rhythm:      rhythm.NewRhythm(newClient(c.Rhythm, &rhythmpb.Rhythm_ServiceDesc)),
		Platform:    platform.NewPlatform(newClient(c.Platform, &platformpb.Platform_ServiceDesc)),
		Integration: integration.NewIntegration(newClient(c.Integration, &integrationpb.Integration_ServiceDesc)),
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
