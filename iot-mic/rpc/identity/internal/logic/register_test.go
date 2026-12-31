package logic

import (
	"database/sql"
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

// TestRegisterRejectsInvalidInput 注册须在计算摘要和写入账号前拒绝不合规凭据。
func TestRegisterRejectsInvalidInput(t *testing.T) {
	service := NewRegisterLogic(t.Context(), &svc.ServiceContext{})
	for _, request := range []*pb.RegisterRequest{
		{Username: " reader", Password: "valid-example", Source: "192.0.2.4"},
		{Username: strings.Repeat("测", 65), Password: "valid-example", Source: "192.0.2.4"},
		{Username: "reader", Password: "short", Source: "192.0.2.4"},
		{Username: "reader", Password: strings.Repeat(" ", 12), Source: "192.0.2.4"},
		{Username: "reader", Password: strings.Repeat("x", 257), Source: "192.0.2.4"},
		{Username: "reader", Password: "valid-example"},
	} {
		if _, err := service.Register(request); status.Code(err) != codes.InvalidArgument {
			t.Errorf("参数未拒绝 %v", err)
		}
	}
}

// TestRegistrationFailsClosed 在存储故障时禁止报告成功，重复变换大小写也须受注册限流。
func TestRegistrationFailsClosed(t *testing.T) {
	cache := redis.NewClient(&redis.Options{Addr: miniredis.RunT(t).Addr()})
	defer cache.Close()
	deps := &svc.ServiceContext{Users: &webAccount{}, Sessions: session.New(cache), Cache: cache}
	service := NewRegisterLogic(t.Context(), deps)
	for i, name := range []string{"example", "EXAMPLE", "Example", "ExAmPle"} {
		request := &pb.RegisterRequest{Username: name, Password: "valid-example", Source: "192.0.2.4"}
		request.ChallengeId, request.Points = validChallenge(t, deps, "register", request.Source)
		reply, err := service.Register(request)
		want := codes.Unavailable
		if i == 3 {
			want = codes.ResourceExhausted
		}
		if reply != nil || status.Code(err) != want || strings.Contains(err.Error(), sql.ErrConnDone.Error()) {
			t.Fatalf("未安全拒绝注册 %v", status.Code(err))
		}
	}
}
