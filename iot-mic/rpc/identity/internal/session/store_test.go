package session_test

import (
	"errors"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/session"
)

// newStore 在进程内模拟 Redis，并冻结服务端时钟以精确检查到期边界。
func newStore(t *testing.T) (*session.Store, *miniredis.Miniredis) {
	t.Helper()
	server := miniredis.RunT(t)
	server.SetTime(start)
	server.ClockTTL(true)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	// 先关闭客户端，再由测试框架回收模拟服务器。
	t.Cleanup(func() { _ = client.Close() })
	return session.New(client), server
}

var start = time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)

// TestCreateAndResolve 检查短令牌与 Cookie 不能互换，且大整数用户 ID 保持精确。
func TestCreateAndResolve(t *testing.T) {
	store, clock := newStore(t)
	const userID = 9007199254740993
	ctx := t.Context()
	tokens, err := store.Create(ctx, userID)
	if err != nil {
		t.Fatal(err)
	}
	if tokens.UserID != userID || tokens.AccessToken == "" || tokens.SessionToken == "" ||
		!tokens.SessionExpiresAt.Equal(start.Add(8*time.Hour)) || !tokens.AccessExpiresAt.Equal(start.Add(15*time.Minute)) {
		t.Fatal("登录未返回完整的会话和到期时间")
	}
	if id, err := store.Resolve(ctx, tokens.AccessToken); err != nil || id != userID {
		t.Fatalf("有效 Bearer 未正确解析 %d %v", id, err)
	}
	if _, err := store.Resolve(ctx, tokens.SessionToken); !errors.Is(err, session.ErrInvalid) {
		t.Fatalf("Cookie 被当作 Bearer 使用 %v", err)
	}
	clock.SetTime(start.Add(15 * time.Minute))
	if _, err := store.Resolve(ctx, tokens.AccessToken); !errors.Is(err, session.ErrInvalid) {
		t.Fatalf("过期 Bearer 应拒绝 %v", err)
	}
}

// TestRestore 保留多标签共享 Cookie，临近绝对到期时截短新令牌寿命。
func TestRestore(t *testing.T) {
	store, clock := newStore(t)
	ctx := t.Context()
	tokens, err := store.Create(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Restore(ctx, tokens.AccessToken); !errors.Is(err, session.ErrInvalid) {
		t.Fatalf("Bearer 被当作 Cookie 使用 %v", err)
	}
	clock.SetTime(start.Add(15 * time.Minute))
	renewed, err := store.Restore(ctx, tokens.SessionToken)
	if err != nil {
		t.Fatal(err)
	}
	if renewed.UserID != 1 || renewed.AccessToken == tokens.AccessToken || renewed.SessionToken != tokens.SessionToken ||
		!renewed.SessionExpiresAt.Equal(tokens.SessionExpiresAt) || !renewed.AccessExpiresAt.Equal(start.Add(30*time.Minute)) {
		t.Fatal("续发应仅更新短令牌")
	}
	clock.SetTime(start.Add(8*time.Hour - time.Second))
	last, err := store.Restore(ctx, tokens.SessionToken)
	if err != nil || !last.AccessExpiresAt.Equal(tokens.SessionExpiresAt) {
		t.Fatalf("续发未按会话到期时间截短 %v", err)
	}
	if id, err := store.Resolve(ctx, last.AccessToken); err != nil || id != 1 {
		t.Fatalf("续发令牌无效 %d %v", id, err)
	}
	clock.SetTime(start.Add(8 * time.Hour))
	if _, err := store.Resolve(ctx, last.AccessToken); !errors.Is(err, session.ErrInvalid) {
		t.Fatalf("到期仍可使用 Bearer %v", err)
	}
	if _, err := store.Restore(ctx, tokens.SessionToken); !errors.Is(err, session.ErrInvalid) {
		t.Fatalf("到期仍可续发 %v", err)
	}
}

// TestLogout 冲突时保留双方会话，退出后仅撤销命中的会话及其所有令牌。
func TestLogout(t *testing.T) {
	store, clock := newStore(t)
	ctx := t.Context()
	a, err := store.Create(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	b, err := store.Create(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	fresh, err := store.Restore(ctx, a.SessionToken)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Logout(ctx, a.AccessToken, b.SessionToken); !errors.Is(err, session.ErrConflict) {
		t.Fatalf("两个有效会话混用应被拒绝 %v", err)
	}
	if id, err := store.Logout(ctx, a.AccessToken, ""); err != nil || id != 1 {
		t.Fatalf("仅凭 Bearer 退出失败 %d %v", id, err)
	}
	for _, token := range []string{a.AccessToken, fresh.AccessToken} {
		if _, err := store.Resolve(ctx, token); !errors.Is(err, session.ErrInvalid) {
			t.Fatalf("已退出会话的令牌仍有效 %v", err)
		}
	}
	if _, err := store.Restore(ctx, a.SessionToken); !errors.Is(err, session.ErrInvalid) {
		t.Fatalf("已退出会话仍可续发 %v", err)
	}
	if _, err := store.Resolve(ctx, b.AccessToken); err != nil {
		t.Fatalf("其他会话受影响 %v", err)
	}
	clock.SetTime(start.Add(15 * time.Minute))
	if id, err := store.Logout(ctx, b.AccessToken, b.SessionToken); err != nil || id != 1 {
		t.Fatalf("Bearer 过期后按 Cookie 退出失败 %d %v", id, err)
	}
	if _, err := store.Logout(ctx, "", b.SessionToken); !errors.Is(err, session.ErrInvalid) {
		t.Fatalf("重复退出不应再返回身份 %v", err)
	}
}

// TestConcurrentLogoutAndRestore 同一会话并发退出仅允许一次命中，同时续发的令牌也不能复活会话。
func TestConcurrentLogoutAndRestore(t *testing.T) {
	store, _ := newStore(t)
	ctx := t.Context()
	tokens, err := store.Create(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}

	gate := make(chan struct{})
	results := make(chan error, 2)
	for range 2 {
		// 模拟两个标签页同时提交相同的退出请求。
		go func() {
			<-gate
			_, err := store.Logout(ctx, tokens.AccessToken, tokens.SessionToken)
			results <- err
		}()
	}
	close(gate)
	fresh, restoreErr := store.Restore(ctx, tokens.SessionToken)
	first, second := <-results, <-results
	if first != nil {
		first, second = second, first
	}
	if first != nil || !errors.Is(second, session.ErrInvalid) {
		t.Fatalf("重复退出只能成功一次 %v %v", first, second)
	}
	if restoreErr == nil {
		_, restoreErr = store.Resolve(ctx, fresh.AccessToken)
	}
	if !errors.Is(restoreErr, session.ErrInvalid) {
		t.Fatalf("退出后并发续发的令牌仍有效 %v", restoreErr)
	}
}

// TestSessionUserID 全流程保留有符号 bigint 值，用户 ID 为零时也能区分注销成功与凭据冲突。
func TestSessionUserID(t *testing.T) {
	store, _ := newStore(t)
	ctx := t.Context()
	for _, want := range []int64{0, -1, 9007199254740993, -9223372036854775808, 9223372036854775807} {
		tokens, err := store.Create(ctx, want)
		if err != nil || tokens.UserID != want {
			t.Errorf("创建会话时用户 ID %d 变为 %d，错误 %v", want, tokens.UserID, err)
			continue
		}
		if got, err := store.Resolve(ctx, tokens.AccessToken); err != nil || got != want {
			t.Errorf("解析时用户 ID %d 变为 %d，错误 %v", want, got, err)
		}
		fresh, err := store.Restore(ctx, tokens.SessionToken)
		if err != nil || fresh.UserID != want {
			t.Errorf("恢复时用户 ID %d 变为 %d，错误 %v", want, fresh.UserID, err)
		}
		if got, err := store.Logout(ctx, tokens.AccessToken, tokens.SessionToken); err != nil || got != want {
			t.Errorf("退出时用户 ID %d 变为 %d，错误 %v", want, got, err)
		}
	}
}

// TestRevokeUser 撤销目标账号所有浏览器及续发的凭据，其他账号与之后的新登录不受影响。
func TestRevokeUser(t *testing.T) {
	store, _ := newStore(t)
	ctx := t.Context()
	const uid = 9007199254740993
	var revoked []session.Tokens
	for range 2 {
		tokens, err := store.Create(ctx, uid)
		if err != nil {
			t.Fatal(err)
		}
		fresh, err := store.Restore(ctx, tokens.SessionToken)
		if err != nil {
			t.Fatal(err)
		}
		revoked = append(revoked, tokens, fresh)
	}
	other, err := store.Create(ctx, uid-1)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.RevokeUser(ctx, uid); err != nil {
		t.Fatal(err)
	}
	next, err := store.Create(ctx, uid)
	if err != nil {
		t.Fatal(err)
	}
	for _, tokens := range revoked {
		if _, err := store.Resolve(ctx, tokens.AccessToken); !errors.Is(err, session.ErrInvalid) {
			t.Fatalf("重新启用后旧 Bearer 仍有效 %v", err)
		}
		if _, err := store.Restore(ctx, tokens.SessionToken); !errors.Is(err, session.ErrInvalid) {
			t.Fatalf("重新启用后旧 Cookie 仍可续发 %v", err)
		}
	}
	for _, tokens := range []session.Tokens{other, next} {
		if id, err := store.Resolve(ctx, tokens.AccessToken); err != nil || id != tokens.UserID {
			t.Fatalf("误撤销有效会话 %d %v", id, err)
		}
	}
}
