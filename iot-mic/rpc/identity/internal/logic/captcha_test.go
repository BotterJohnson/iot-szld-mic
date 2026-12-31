package logic

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/session"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestCaptchaRequired 登录与注册缺少图形验证时须在账号查询、密码校验和新增账号之前拒绝。
func TestCaptchaRequired(t *testing.T) {
	ctx := t.Context()
	cache := redis.NewClient(&redis.Options{Addr: miniredis.RunT(t).Addr()})
	defer cache.Close()
	deps := &svc.ServiceContext{Users: &webAccount{}, Sessions: session.New(cache), Cache: cache}
	_, loginErr := NewLoginLogic(ctx, deps).Login(&pb.LoginRequest{Username: "reader", Password: "valid-example", Source: "192.0.2.1"})
	_, registerErr := NewRegisterLogic(ctx, deps).Register(&pb.RegisterRequest{Username: "reader", Password: "valid-example", Source: "192.0.2.1"})
	for _, err := range []error{loginErr, registerErr} {
		if status.Code(err) != codes.InvalidArgument || status.Convert(err).Message() != "图形验证失败，请重试" {
			t.Errorf("未拒绝缺少图形验证的请求 %v", status.Code(err))
		}
	}
}

// challengeAnswer 只读取本测试的内存 Redis 存储的答案，不在生产服务设置跳过校验的通道。
type challengeAnswer struct {
	Points []*pb.CaptchaPoint
}

// validChallenge 通过真实 RPC 逻辑生成新图，构造隔离测试的三次正确点击。
func validChallenge(t *testing.T, deps *svc.ServiceContext, purpose, source string) (string, []*pb.CaptchaPoint) {
	t.Helper()
	ctx := t.Context()
	reply, err := NewCreateCaptchaLogic(ctx, deps).CreateCaptcha(&pb.CreateCaptchaRequest{Purpose: purpose, Source: source})
	if err != nil || reply.GetChallengeId() == "" || !strings.HasPrefix(reply.GetImage(), "data:image/png;base64,") || reply.GetExpiresAt() == 0 {
		t.Fatalf("申请图形失败 %v", err)
	}
	raw, err := deps.Cache.Get(ctx, "identity:captcha:challenge:"+reply.ChallengeId).Bytes()
	var answer challengeAnswer
	if err != nil || json.Unmarshal(raw, &answer) != nil || len(answer.Points) != 3 {
		t.Fatal("测试图形缺少点击序列")
	}
	return reply.ChallengeId, answer.Points
}

// TestCaptchaConsumedBeforePassword 即便密码错误也消耗挑战，重复使用时不再校验账号。
func TestCaptchaConsumedBeforePassword(t *testing.T) {
	cache := redis.NewClient(&redis.Options{Addr: miniredis.RunT(t).Addr()})
	defer cache.Close()
	deps := &svc.ServiceContext{Users: &webAccount{}, Sessions: session.New(cache), Cache: cache}
	login := NewLoginLogic(t.Context(), deps)
	request := &pb.LoginRequest{Username: "reader", Password: "wrong-attempt", Source: "192.0.2.5"}
	request.ChallengeId, request.Points = validChallenge(t, deps, "login", request.Source)
	if reply, err := login.Login(request); err != nil || reply.GetResult() != "failure" {
		t.Fatalf("正确图形未进入密码校验 %v", err)
	}
	if _, err := login.Login(request); status.Code(err) != codes.InvalidArgument {
		t.Fatal("错误密码后仍能复用验证码")
	}
}
