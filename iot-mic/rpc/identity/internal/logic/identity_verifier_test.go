package logic

import (
	"context"
	"database/sql"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/session"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// testVerifier 只模拟身份核验和本地账号绑定，不提供角色、权限或令牌。
type testVerifier struct {
	id       *int64
	calls    int
	rechecks int
}

// Verify 模拟已核实的外部主体，只有绑定本地账号后才可以继续。
func (v *testVerifier) Verify(context.Context, string, string) (svc.IdentityProof, error) {
	v.calls++
	return svc.IdentityProof{
		LocalUserID: v.id,
		// 记录签发前的复核，验证公共流程仅在本地授权通过后才允许回调。
		WithCurrent: func(issue func() error) error {
			v.rechecks++
			return issue()
		},
	}, nil
}

// TestReplaceVerifierKeepsLocalAuthorization 更换身份来源后仍须通过验证码、账号绑定、状态、授权和签发复核。
func TestReplaceVerifierKeepsLocalAuthorization(t *testing.T) {
	ctx := t.Context()
	cache := redis.NewClient(&redis.Options{Addr: miniredis.RunT(t).Addr()})
	defer cache.Close()
	account := &webAccount{profile: &pb.Profile{UserId: 13, Username: "reader"}}
	verifier := &testVerifier{}
	deps := &svc.ServiceContext{Users: account, Verifier: verifier, Sessions: session.New(cache), Cache: cache}
	login := NewLoginLogic(ctx, deps)
	req := &pb.LoginRequest{Username: "subject", Password: "test-local-assertion", Source: "192.0.2.25"}
	if _, err := login.Login(req); status.Code(err) != codes.InvalidArgument || verifier.calls != 0 {
		t.Fatal("验证码通过前不得调用核验器")
	}
	// 每次使用新挑战，保留生产的验证码消费与来源限流。
	attempt := func(want string) *pb.LoginReply {
		t.Helper()
		req.ChallengeId, req.Points = validChallenge(t, deps, "login", req.Source)
		reply, err := login.Login(req)
		if err != nil || reply.GetResult() != want || (reply.GetSession() != nil) != (want == "success") {
			t.Fatalf("身份核验结果不符合预期 %s", want)
		}
		return reply
	}
	if attempt("failure").UserId != nil {
		t.Fatal("无本地绑定时不得伪造审计账号")
	}
	id := int64(13)
	verifier.id = &id
	account.err = sql.ErrNoRows
	attempt("denied")
	account.err = nil
	attempt("denied")
	if verifier.rechecks != 0 {
		t.Fatal("停用或无授权的账号不得进入签发阶段")
	}
	account.profile.Roles = []string{"reader"}
	account.profile.Permissions = []string{"account.view"}
	reply := attempt("success")
	got, err := deps.Sessions.Resolve(ctx, reply.Session.AccessToken)
	if err != nil || got != id || verifier.rechecks != 1 || reply.GetUserId() != id {
		t.Fatal("应按本地账号权限签发一次会话")
	}
}

// TestLocalVerifierKeepsAuditIdentity 无账号与口令错误都拒绝，只有已知账号可供内部审计关联。
func TestLocalVerifierKeepsAuditIdentity(t *testing.T) {
	verifier := localPasswordVerifier{users: &webAccount{}}
	for _, name := range []string{"missing", "reader"} {
		proof, err := verifier.Verify(t.Context(), name, "invalid")
		if err != nil || proof.WithCurrent != nil || (proof.LocalUserID != nil) != (name == "reader") {
			t.Fatal("错误凭据的审计身份或签发权限不符合预期")
		}
	}
}
