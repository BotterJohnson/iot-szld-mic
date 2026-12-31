package captcha_test

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/captcha"
)

// issueFixture 仅在内存库中预置三个已知目标，验证时仍走正式消费路径。
func issueFixture(t *testing.T, client *redis.Client) []captcha.Point {
	t.Helper()
	data := fmt.Sprintf(`{"Binding":"login:%x","Points":[{"X":52,"Y":105},{"X":160,"Y":195},{"X":268,"Y":105}]}`, sha256.Sum256([]byte{192, 0, 2, 34}))
	if err := client.Set(t.Context(), "identity:captcha:challenge:"+id, data, 120*time.Second).Err(); err != nil {
		t.Fatal(err)
	}
	return []captcha.Point{{X: 52, Y: 105}, {X: 160, Y: 195}, {X: 268, Y: 105}}
}

// TestVerifyOnce 顺序正确且点在图标内可通过，重复提交必须拒绝。
func TestVerifyOnce(t *testing.T) {
	client, _ := newClient(t)
	points := issueFixture(t, client)
	points[0].X += 13
	if err := captcha.Verify(t.Context(), client, "login", source, id, points); err != nil {
		t.Fatalf("首次有效点选失败 %v", err)
	}
	if err := captcha.Verify(t.Context(), client, "login", source, id, points); !errors.Is(err, captcha.ErrInvalid) {
		t.Fatalf("重复点选未被拒绝 %v", err)
	}
}

const (
	source = "192.0.2.34"
	id     = "0123456789abcdef0123456789abcdef"
)

// TestWrongSubmissionConsumes 错序、越界、缺点、多点、跨用途和跨来源都不能通过或重试。
func TestWrongSubmissionConsumes(t *testing.T) {
	client, _ := newClient(t)
	a, b, c := captcha.Point{X: 52, Y: 105}, captcha.Point{X: 160, Y: 195}, captcha.Point{X: 268, Y: 105}
	// invalidCase 保存一次失败提交的上下文和点选顺序。
	type invalidCase struct {
		name, purpose, ip string
		points            []captcha.Point
	}
	for _, tc := range []invalidCase{
		{"交换顺序", "login", source, []captcha.Point{b, a, c}},
		{"点击空白", "login", source, []captcha.Point{{X: 77, Y: 105}, b, c}},
		{"负数", "login", source, []captcha.Point{{X: -1, Y: 105}, b, c}},
		{"整数越界平方回绕", "login", source, []captcha.Point{{X: 65536 + 52, Y: 105}, b, c}},
		{"少点", "login", source, []captcha.Point{a, b}},
		{"多点", "login", source, []captcha.Point{a, b, c, b}},
		{"跨用途", "register", source, []captcha.Point{a, b, c}},
		{"跨来源", "login", "192.0.2.35", []captcha.Point{a, b, c}},
	} {
		valid := issueFixture(t, client)
		if err := captcha.Verify(t.Context(), client, tc.purpose, tc.ip, id, tc.points); !errors.Is(err, captcha.ErrInvalid) {
			t.Errorf("%s未被拒绝 %v", tc.name, err)
		}
		if err := captcha.Verify(t.Context(), client, "login", source, id, valid); !errors.Is(err, captcha.ErrInvalid) {
			t.Errorf("%s后挑战仍可使用 %v", tc.name, err)
		}
	}
}

// newClient 为每个测试提供独立的 Redis 与可控的过期时间。
func newClient(t *testing.T) (*redis.Client, *miniredis.Miniredis) {
	t.Helper()
	db := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: db.Addr()})
	// 先释放连接，再由测试框架停止内存服务。
	t.Cleanup(func() { _ = client.Close() })
	return client, db
}

// TestInvalidSubmissionLimit 无效尝试也按来源计数，两种用途共用一分钟额度。
func TestInvalidSubmissionLimit(t *testing.T) {
	client, db := newClient(t)
	for range 30 {
		if err := captcha.Verify(t.Context(), client, "login", source, id, nil); !errors.Is(err, captcha.ErrInvalid) {
			t.Fatalf("无效挑战应被拒绝 %v", err)
		}
	}
	if err := captcha.Verify(t.Context(), client, "register", source, id, nil); !errors.Is(err, captcha.ErrLimited) {
		t.Fatalf("切换用途绕过提交限制 %v", err)
	}
	if err := captcha.Verify(t.Context(), client, "register", "192.0.2.35", id, nil); !errors.Is(err, captcha.ErrInvalid) {
		t.Fatalf("其他来源受到影响 %v", err)
	}
	db.FastForward(time.Minute)
	if err := captcha.Verify(t.Context(), client, "login", source, id, nil); !errors.Is(err, captcha.ErrInvalid) {
		t.Fatalf("窗口结束仍受限 %v", err)
	}
}
