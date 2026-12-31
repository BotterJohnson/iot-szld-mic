package logic

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/password"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/session"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// webAccount 只替代 PostgreSQL 的查询结果，以便在两次请求之间模拟用户权限变化。
type webAccount struct {
	hash    string
	profile *pb.Profile
	err     error
}

// CreatePending 模拟只读账号库，注册写入故障必须对外隐藏存储细节。
func (a *webAccount) CreatePending(context.Context, string, string) (bool, error) {
	return false, sql.ErrConnDone
}

// Credentials 按 PostgreSQL 查无账号时的语义返回空记录错误。
func (a *webAccount) Credentials(_ context.Context, name string) (int64, string, error) {
	if name != "reader" {
		return 0, "", sql.ErrNoRows
	}
	return 13, a.hash, nil
}

// WithCurrentCredentials 模拟取锁后复核账号状态及当前密码摘要。
func (a *webAccount) WithCurrentCredentials(_ context.Context, id int64, hash string, issue func() error) error {
	if id != 13 || hash != a.hash {
		return sql.ErrNoRows
	}
	if a.err != nil {
		return a.err
	}
	return issue()
}

// Profile 反映本次查询时的账号状态和授权。
func (a *webAccount) Profile(_ context.Context, id int64) (*pb.Profile, error) {
	if id != 13 {
		return nil, sql.ErrNoRows
	}
	return a.profile, a.err
}

// TestWebSessionRechecksPermissions 登录后撤权、停用和权限服务故障时，旧令牌都不能继续得到之前的权限。
func TestWebSessionRechecksPermissions(t *testing.T) {
	ctx := t.Context()
	cache := redis.NewClient(&redis.Options{Addr: miniredis.RunT(t).Addr()})
	defer cache.Close()
	hash, err := password.Hash("isolated-test-only")
	if err != nil {
		t.Fatal(err)
	}
	account := &webAccount{hash: hash, profile: &pb.Profile{
		UserId: 13, Username: "reader", Roles: []string{"viewer"},
		Permissions: []string{"account.view", "login_log.view"},
		Menus:       []*pb.Menu{{Code: "account", Kind: "page"}, {Code: "login-records", Kind: "page"}},
	}}
	deps := &svc.ServiceContext{Users: account, Sessions: session.New(cache), Cache: cache}
	login := NewLoginLogic(ctx, deps)
	request := &pb.LoginRequest{Username: "reader", Password: "isolated-test-only", Source: "127.0.0.1"}
	request.ChallengeId, request.Points = validChallenge(t, deps, "login", request.Source)
	result, err := login.Login(request)
	if err != nil || result.GetResult() != "success" || result.GetUserId() != 13 || result.GetSession().GetSessionToken() == "" {
		t.Fatalf("有效账号未建立会话 %v", err)
	}
	auth := NewAuthenticateLogic(ctx, deps)
	check := &pb.AuthenticateRequest{Action: "login_log.view", AccessToken: result.Session.AccessToken}
	if _, err = auth.Authenticate(check); err != nil {
		t.Fatal(err)
	}
	account.profile.Menus = nil
	account.profile.Permissions = []string{"login_log.view"}
	if _, err = auth.Authenticate(check); err != nil {
		t.Errorf("隐藏菜单或撤销首页权限不应撤销独立接口权限 %v", err)
	}
	account.profile.Permissions = []string{"account.view"}
	account.profile.Menus = append(account.profile.Menus, &pb.Menu{Code: "login-records", Kind: "page"})
	if _, err = auth.Authenticate(check); status.Code(err) != codes.PermissionDenied {
		t.Fatal("仅有菜单仍可访问")
	}
	account.profile.Permissions = nil
	account.profile.Roles = nil
	account.profile.Menus = nil
	if _, err = auth.Authenticate(check); status.Code(err) != codes.PermissionDenied {
		t.Fatal("无授权时仍可访问业务接口")
	}
	me, err := auth.Authenticate(&pb.AuthenticateRequest{AccessToken: check.AccessToken})
	if err != nil || me.GetUserId() != 13 || len(me.GetPermissions()) != 0 {
		t.Errorf("撤权后应可刷新本人身份和空权限 %v", err)
	}
	if _, err = NewRestoreLogic(ctx, deps).Restore(&pb.RestoreRequest{SessionToken: result.Session.SessionToken}); status.Code(err) != codes.PermissionDenied {
		t.Fatal("无授权时仍可恢复业务会话")
	}
	account.err = errors.New("不可对外暴露的内部错误")
	if _, err = auth.Authenticate(check); status.Code(err) != codes.Unavailable || status.Convert(err).Message() == account.err.Error() {
		t.Fatal("权限查询失败应关闭访问且不对外暴露细节")
	}
	account.err = sql.ErrNoRows
	if _, err = auth.Authenticate(check); status.Code(err) != codes.Unauthenticated {
		t.Fatal("账号禁用后仍可访问")
	}
}

// TestRestoreAndLogout 恢复只换短令牌，退出后新旧凭据均失效且无法再恢复。
func TestRestoreAndLogout(t *testing.T) {
	ctx := t.Context()
	cache := redis.NewClient(&redis.Options{Addr: miniredis.RunT(t).Addr()})
	defer cache.Close()
	account := &webAccount{profile: &pb.Profile{
		UserId: 13, Username: "reader", Roles: []string{"viewer"},
		Permissions: []string{"account.view"}, Menus: []*pb.Menu{{Code: "account", Kind: "page"}},
	}}
	deps := &svc.ServiceContext{Users: account, Sessions: session.New(cache)}
	original, err := deps.Sessions.Create(ctx, 13)
	if err != nil {
		t.Fatal(err)
	}
	restore := NewRestoreLogic(ctx, deps)
	cookie := &pb.RestoreRequest{SessionToken: original.SessionToken}
	fresh, err := restore.Restore(cookie)
	if err != nil || fresh.GetAccessToken() == "" || fresh.GetAccessToken() == original.AccessToken || fresh.GetSessionExpiresAt() != original.SessionExpiresAt.Unix() {
		t.Fatalf("恢复未能保留原会话 %v", err)
	}
	out, err := NewLogoutLogic(ctx, &svc.ServiceContext{Sessions: deps.Sessions}).Logout(&pb.LogoutRequest{SessionToken: cookie.SessionToken})
	if err != nil || out.GetUserId() != 13 {
		t.Fatalf("注销缺失审计标识 %v", err)
	}
	for _, token := range []string{original.AccessToken, fresh.AccessToken} {
		if _, err := NewAuthenticateLogic(ctx, deps).Authenticate(&pb.AuthenticateRequest{AccessToken: token}); status.Code(err) != codes.Unauthenticated {
			t.Fatal("注销后令牌仍可使用")
		}
	}
	if _, err := restore.Restore(cookie); status.Code(err) != codes.Unauthenticated {
		t.Fatal("注销后仍可恢复")
	}
}

// resettingAccount 模拟密码已通过初验、加载授权时管理员刚完成重置。
type resettingAccount struct{ *webAccount }

// Profile 在授权返回之前切换当前摘要，复现登录和重置密码交错。
func (a resettingAccount) Profile(ctx context.Context, id int64) (*pb.Profile, error) {
	a.hash = "changed-after-verification"
	return a.webAccount.Profile(ctx, id)
}

// TestLoginRejectsConcurrentReset 验证旧密码通过初验后，若重置先完成就不能再颁发会话。
func TestLoginRejectsConcurrentReset(t *testing.T) {
	ctx := t.Context()
	cache := redis.NewClient(&redis.Options{Addr: miniredis.RunT(t).Addr()})
	defer cache.Close()
	hash, err := password.Hash("isolated-before-reset")
	if err != nil {
		t.Fatal(err)
	}
	account := resettingAccount{&webAccount{hash: hash, profile: &pb.Profile{
		UserId: 13, Username: "reader", Roles: []string{"viewer"}, Permissions: []string{"account.view"},
	}}}
	deps := &svc.ServiceContext{Users: account, Sessions: session.New(cache), Cache: cache}
	request := &pb.LoginRequest{Username: "reader", Password: "isolated-before-reset", Source: "192.0.2.17"}
	request.ChallengeId, request.Points = validChallenge(t, deps, "login", request.Source)
	result, err := NewLoginLogic(ctx, deps).Login(request)
	if err != nil || result.GetResult() != "denied" || result.GetSession() != nil {
		t.Fatalf("签发时凭据已变更，应拒绝登录 %v", err)
	}
}
