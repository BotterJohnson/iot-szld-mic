package captcha_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"image/png"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/captcha"
)

// TestCreateBoundary 未知用途、无效来源及不符合格式的换图标识不签发。
func TestCreateBoundary(t *testing.T) {
	client, _ := newClient(t)
	for _, input := range [][3]string{{"other", source, ""}, {"login", "", ""}, {"login", source, "bad-id"}} {
		ch, err := captcha.Create(t.Context(), client, input[0], input[1], input[2])
		if !errors.Is(err, captcha.ErrInvalid) || ch != (captcha.Challenge{}) {
			t.Errorf("非法参数仍可取图 %v", err)
		}
	}
}

// TestChallengeExpires 有效期两分钟，过期后拒绝旧点位并允许刷新。
func TestChallengeExpires(t *testing.T) {
	client, db := newClient(t)
	ctx := t.Context()
	ch, err := captcha.Create(ctx, client, "login", source, "")
	if err != nil {
		t.Fatal(err)
	}
	db.FastForward(119 * time.Second)
	points := issuedPoints(t, client, ch)
	db.FastForward(time.Second)
	if err := captcha.Verify(ctx, client, "login", source, ch.ID, points); !errors.Is(err, captcha.ErrInvalid) {
		t.Fatalf("过期挑战仍可提交 %v", err)
	}
	if _, err := captcha.Create(ctx, client, "login", source, ch.ID); err != nil {
		t.Fatalf("过期后无法换图 %v", err)
	}
}

// TestCreateLimit 切换用途或同一地址的映射写法都不重置限额，提交另行计次。
func TestCreateLimit(t *testing.T) {
	client, db := newClient(t)
	ctx := t.Context()
	var ch captcha.Challenge
	for range 30 {
		var err error
		ch, err = captcha.Create(ctx, client, "login", source, ch.ID)
		if err != nil {
			t.Fatal(err)
		}
	}
	if _, err := captcha.Create(ctx, client, "register", "::ffff:192.0.2.34", ""); !errors.Is(err, captcha.ErrLimited) {
		t.Errorf("超过取图上限仍放行 %v", err)
	}
	if err := captcha.Verify(ctx, client, "login", source, ch.ID, issuedPoints(t, client, ch)); err != nil {
		t.Errorf("提交受取图限额影响 %v", err)
	}
	db.FastForward(time.Minute)
	if _, err := captcha.Create(ctx, client, "register", source, ""); err != nil {
		t.Errorf("取图限额未恢复 %v", err)
	}
}

// TestConcurrentVerification 同一张有效图片在并发请求中仅允许一次成功。
func TestConcurrentVerification(t *testing.T) {
	client, _ := newClient(t)
	ctx := t.Context()
	ch, err := captcha.Create(ctx, client, "login", source, "")
	if err != nil {
		t.Fatal(err)
	}
	points := issuedPoints(t, client, ch)
	start := make(chan struct{})
	result := make(chan error, 8)
	for range cap(result) {
		// 等待统一放行后以相同顺序提交同一张图。
		go func() {
			<-start
			result <- captcha.Verify(ctx, client, "login", source, ch.ID, points)
		}()
	}
	close(start)
	ok := 0
	for range cap(result) {
		if err := <-result; err == nil {
			ok++
		} else if !errors.Is(err, captcha.ErrInvalid) {
			t.Errorf("并发提交异常 %v", err)
		}
	}
	if ok != 1 {
		t.Errorf("并发通过 %d 次，期望 1 次", ok)
	}
}

// TestRefresh 同一用途且同源才能换图，换图成功后旧图立即失效。
func TestRefresh(t *testing.T) {
	client, _ := newClient(t)
	ctx := t.Context()
	ch, err := captcha.Create(ctx, client, "login", source, "")
	if err != nil {
		t.Fatal(err)
	}
	original := issuedPoints(t, client, ch)
	if _, err := captcha.Create(ctx, client, "register", source, ch.ID); !errors.Is(err, captcha.ErrInvalid) {
		t.Error("跨用途换图未被拒绝")
	}
	if _, err := captcha.Create(ctx, client, "login", "192.0.2.38", ch.ID); !errors.Is(err, captcha.ErrInvalid) {
		t.Error("跨来源换图未被拒绝")
	}
	issuedPoints(t, client, ch)
	next, err := captcha.Create(ctx, client, "login", source, ch.ID)
	if err != nil || next.ID == ch.ID || next.Image == ch.Image {
		t.Fatalf("未更换图片 %v", err)
	}
	if err := captcha.Verify(ctx, client, "login", source, ch.ID, original); !errors.Is(err, captcha.ErrInvalid) {
		t.Errorf("换图后旧图未失效 %v", err)
	}
	if err := captcha.Verify(ctx, client, "login", source, next.ID, issuedPoints(t, client, next)); err != nil {
		t.Errorf("新图不可用 %v", err)
	}
}

// issuedPoints 仅从隔离内存库读取本轮签发的点位，用于真实校验，不解析图片。
func issuedPoints(t *testing.T, client *redis.Client, ch captcha.Challenge) []captcha.Point {
	t.Helper()
	raw, err := client.Get(t.Context(), "identity:captcha:challenge:"+ch.ID).Bytes()
	if err != nil {
		t.Fatal(err)
	}
	// record 仅读取测试所需的有序点位。
	var record struct{ Points []captcha.Point }
	if err := json.Unmarshal(raw, &record); err != nil || len(record.Points) != 3 {
		t.Fatal("未签发三点挑战")
	}
	return record.Points
}

// TestCreate 签发点选图，使用 Redis 返回的实际过期时间和原始逻辑坐标校验。
func TestCreate(t *testing.T) {
	client, db := newClient(t)
	now := time.Unix(1800000000, 0)
	db.SetTime(now)
	ch, err := captcha.Create(t.Context(), client, "register", source, "")
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile("^[a-f0-9]{32}$").MatchString(ch.ID) || ch.ExpiresAt != now.Unix()+120 {
		t.Fatal("签发标识或有效期错误")
	}
	data, ok := strings.CutPrefix(ch.Image, "data:image/png;base64,")
	raw, err := base64.StdEncoding.DecodeString(data)
	if !ok || err != nil {
		t.Fatal("未返回 PNG 数据地址")
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(raw))
	if err != nil || cfg.Width != 640 || cfg.Height != 480 {
		t.Fatal("图片尺寸或编码错误")
	}
	if err := captcha.Verify(t.Context(), client, "register", source, ch.ID, issuedPoints(t, client, ch)); err != nil {
		t.Fatalf("注册挑战验证失败 %v", err)
	}
}
