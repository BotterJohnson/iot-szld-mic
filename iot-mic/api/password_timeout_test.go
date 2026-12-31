package main

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/config"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/auth"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/logic/useradmin"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
)

// timeoutProbe 复用身份替身，捕获网关传给 RPC 的选项，无需实际等待超时。
type timeoutProbe struct {
	identityStub
	calls [][]grpc.CallOption
}

// Login 记录密码校验的时限。
func (p *timeoutProbe) Login(ctx context.Context, req *identity.LoginRequest, opts ...grpc.CallOption) (*identity.LoginReply, error) {
	p.calls = append(p.calls, opts)
	return p.identityStub.Login(ctx, req, opts...)
}

// Register 记录注册时计算摘要的时限。
func (p *timeoutProbe) Register(ctx context.Context, req *identity.RegisterRequest, opts ...grpc.CallOption) (*identity.RegisterReply, error) {
	p.calls = append(p.calls, opts)
	return p.identityStub.Register(ctx, req, opts...)
}

// CreateUser 分别捕获有密码和无密码的创建请求。
func (p *timeoutProbe) CreateUser(_ context.Context, _ *identity.UserAdminCreateRequest, opts ...grpc.CallOption) (*identity.UserAdminWriteReply, error) {
	p.calls = append(p.calls, opts)
	return &identity.UserAdminWriteReply{Id: 7}, nil
}

// ResetUserPassword 记录密码重置时限，不触碰真实用户。
func (p *timeoutProbe) ResetUserPassword(_ context.Context, req *identity.UserAdminResetRequest, opts ...grpc.CallOption) (*identity.UserAdminWriteReply, error) {
	p.calls = append(p.calls, opts)
	return &identity.UserAdminWriteReply{Id: req.Id}, nil
}

// Restore 用普通会话恢复验证不会继承上一项操作的超时设置。
func (p *timeoutProbe) Restore(ctx context.Context, req *identity.RestoreRequest, opts ...grpc.CallOption) (*identity.SessionReply, error) {
	p.calls = append(p.calls, opts)
	return p.identityStub.Restore(ctx, req, opts...)
}

// TestPasswordRPCTimeout 只放宽计算口令摘要的单次调用，保留其余请求的默认时限。
func TestPasswordRPCTimeout(t *testing.T) {
	var c config.Config
	if err := conf.Load("etc/gateway-api.yaml", &c); err != nil || c.Timeout != 3500 || c.Identity.Timeout != 1000 || !c.Identity.Middlewares.Timeout {
		t.Fatal("HTTP 或普通身份 RPC 的超时策略发生变化")
	}
	p := &timeoutProbe{}
	p.result = "failure"
	s := &svc.ServiceContext{Config: c, Identity: p, Platform: &platformStub{}}
	ctx := t.Context()
	points := []types.CaptchaPoint{}
	_, _ = auth.NewLoginLogic(ctx, s).Login(&types.LoginRequest{ChallengeId: captchaID, Points: points, Password: "test-password"}, "127.0.0.1")
	_, _ = auth.NewRegisterLogic(ctx, s).Register(&types.RegisterRequest{ChallengeId: captchaID, Points: points, Password: "test-password"}, "127.0.0.1")
	create := useradmin.NewCreateUserLogic(ctx, s)
	_, _ = create.CreateUser(1, &types.UserAdminCreateRequest{Client: "web", Password: "test-password"})
	_, _ = useradmin.NewResetUserPasswordLogic(ctx, s).ResetUserPassword(1, &types.UserAdminResetRequest{Client: "web", Id: "7", NewPassword: "test-password"})
	_, _ = create.CreateUser(1, &types.UserAdminCreateRequest{Client: "web"})
	_, _ = auth.NewRestoreLogic(ctx, s).Restore("test-token")

	expected := []grpc.CallOption{zrpc.WithCallTimeout(1900 * time.Millisecond)}
	if len(p.calls) != 6 {
		t.Fatalf("预期各调用一次，共收到 %d 次", len(p.calls))
	}
	for i, method := range []string{"登录", "注册", "带密码建号", "密码重置", "无密码建号", "会话恢复"} {
		if i < 4 && !reflect.DeepEqual(p.calls[i], expected) || i >= 4 && len(p.calls[i]) != 0 {
			t.Errorf("%s 的 RPC 超时选项不符合预期", method)
		}
	}
}
