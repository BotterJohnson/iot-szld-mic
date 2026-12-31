package session_test

import (
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/session"
)

// TestLoginLimits 账号和来源各自计数，成功登录只清理账号，固定窗口自然解除来源限制。
func TestLoginLimits(t *testing.T) {
	store, clock := newStore(t)
	ctx := t.Context()
	const account, source = "operator", "192.0.2.1"
	for i := range 5 {
		if err := store.FailLogin(ctx, account, source); err != nil {
			t.Fatalf("第 %d 次记录失败 %v", i+1, err)
		}
	}
	if err := store.CheckLogin(ctx, account, "192.0.2.2"); !errors.Is(err, session.ErrLimited) {
		t.Fatalf("切换来源绕过了账号限制 %v", err)
	}
	if err := store.FailLogin(ctx, account, source); !errors.Is(err, session.ErrLimited) {
		t.Fatalf("并发失败超过阈值应被拒绝 %v", err)
	}
	if err := store.ClearFailures(ctx, account); err != nil {
		t.Fatal(err)
	}
	if err := store.CheckLogin(ctx, account, source); err != nil {
		t.Fatalf("账号限制未清除 %v", err)
	}
	clock.SetTime(start.Add(14 * time.Minute))
	for i := range 25 {
		if err := store.FailLogin(ctx, strconv.Itoa(i), source); err != nil {
			t.Fatalf("第 %d 次记录来源失败 %v", i+6, err)
		}
	}
	if err := store.CheckLogin(ctx, "another", source); !errors.Is(err, session.ErrLimited) {
		t.Fatalf("切换账号绕过了来源限制 %v", err)
	}
	clock.SetTime(start.Add(15 * time.Minute))
	if err := store.CheckLogin(ctx, "another", source); err != nil {
		t.Fatalf("首个失败窗口到期未解除 %v", err)
	}
}

// TestRegistrationLimits 注册按账号和来源分别计次，登录失败与清理都不能改变注册额度。
func TestRegistrationLimits(t *testing.T) {
	store, clock := newStore(t)
	ctx := t.Context()
	const account, source = "operator", "192.0.2.1"
	for range 5 {
		if err := store.FailLogin(ctx, account, source); err != nil {
			t.Fatal(err)
		}
	}
	for i := range 3 {
		if err := store.CheckRegistration(ctx, account, source); err != nil {
			t.Fatalf("第 %d 次注册受到登录限额影响 %v", i+1, err)
		}
	}
	if err := store.ClearFailures(ctx, account); err != nil {
		t.Fatal(err)
	}
	clock.SetTime(start.Add(14 * time.Minute))
	if err := store.CheckRegistration(ctx, account, "192.0.2.2"); !errors.Is(err, session.ErrLimited) {
		t.Fatalf("同账号第 4 次注册应被拒绝 %v", err)
	}
	for i := range 7 {
		if err := store.CheckRegistration(ctx, strconv.Itoa(i), source); err != nil {
			t.Fatalf("同来源第 %d 次注册应放行 %v", i+4, err)
		}
	}
	if err := store.CheckRegistration(ctx, "other", source); !errors.Is(err, session.ErrLimited) {
		t.Fatalf("同来源第 11 次注册应被拒绝 %v", err)
	}
	if err := store.CheckLogin(ctx, account, source); err != nil {
		t.Fatalf("注册限流影响登录 %v", err)
	}
	clock.SetTime(start.Add(15 * time.Minute))
	if err := store.CheckRegistration(ctx, account, source); err != nil {
		t.Fatalf("固定窗口到期后未解除注册限制 %v", err)
	}
}
