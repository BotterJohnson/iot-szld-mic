package main

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"google.golang.org/grpc/codes"
	grpcstatus "google.golang.org/grpc/status"
)

// 测试使用固定的虚构挑战和坐标，方便检验分派与日志脱敏。
const captchaID = "1234567890abcdef1234567890abcdef"
const captchaPayload = `"challengeId":"` + captchaID + `","points":[{"x":0,"y":60},{"x":319,"y":239},{"x":111,"y":130}]`

// TestCaptchaEndpoint 检查验证码用途、来源、刷新参数、图片返回及禁用缓存。
func TestCaptchaEndpoint(t *testing.T) {
	serve, id, _ := sessionApp(t)
	logs := captureLogs(t)
	// 仅允许一组受支持的用途与前一挑战 ID。
	for _, tc := range []struct {
		query string
		want  int
	}{
		{"purpose=login", 200},
		{"purpose=register&previousId=" + captchaID, 200},
		{"purpose=other", 400},
		{"purpose=register&purpose=login", 400},
		{"purpose=login&previousId=bad", 400},
		{"", 400},
	} {
		req := httptest.NewRequest("GET", "https://example.test/api/v1/auth/captcha?"+tc.query, nil)
		req.Header.Set("X-Forwarded-For", "203.0.113.222")
		w := httptest.NewRecorder()
		id.captchas = nil
		serve(w, req)
		if w.Code != tc.want || w.Header().Get("Cache-Control") != "no-store" || len(w.Header().Values("Set-Cookie")) != 0 {
			t.Fatalf("取验证码期望 HTTP %d，得到 %d，检查缓存和 Cookie", tc.want, w.Code)
		}
		if w.Code == 200 {
			if len(id.captchas) != 1 || id.captchas[0].Purpose != req.URL.Query().Get("purpose") || id.captchas[0].PreviousId != req.URL.Query().Get("previousId") || id.captchas[0].Source != "192.0.2.1" {
				t.Fatal("验证码用途、旧图或来源错误")
			}
			// 浏览器只能拿到图片和到期时间，不能获得答案或实际目标坐标。
			var got struct {
				Code             int
				TraceID, Message string
				// 验证允许显示的三个字段。
				Data struct {
					ChallengeID, Image string
					ExpiresAt          int64
				}
			}
			dec := json.NewDecoder(w.Body)
			dec.DisallowUnknownFields()
			if err := dec.Decode(&got); err != nil || got.Data.ChallengeID != captchaID || got.Data.Image != "SECRET_IMAGE" || got.Data.ExpiresAt <= 0 {
				t.Fatal("图形挑战响应字段有误")
			}
			checkTrace(t, got.TraceID)
		} else if len(id.captchas) != 0 {
			t.Fatal("无效查询不应生成验证码")
		}
		if strings.Contains(logs.String(), captchaID) || strings.Contains(logs.String(), "SECRET_IMAGE") {
			t.Fatal("验证码标识或图片泄漏到日志")
		}
	}
}

// checkCaptchaSubmission 核对凭证和三点的顺序，原点的 x=0 也须保留。
func checkCaptchaSubmission(t *testing.T, challenge string, points []*identity.CaptchaPoint) {
	t.Helper()
	if challenge != captchaID || len(points) != 3 || points[0].X != 0 || points[0].Y != 60 || points[1].X != 319 || points[1].Y != 239 || points[2].X != 111 || points[2].Y != 130 {
		t.Fatal("验证码编号或坐标传递不准确")
	}
}

// TestCaptchaMissingCoordinate 明确区分未提供 x 与合法的 x=0，避免缺失值被 Proto 默认值替代。
func TestCaptchaMissingCoordinate(t *testing.T) {
	serve, id, _ := sessionApp(t)
	w := httptest.NewRecorder()
	serve(w, authRequest("login", strings.Replace(loginJSON, `"x":0,`, "", 1)))
	if w.Code != 400 || len(id.logins) != 0 {
		t.Fatal("漏传的坐标被当作合法零值")
	}
}

// TestCaptchaFailure 身份服务判定图形挑战无效时使用专门的静态文案，不泄露错误细节或凭证。
func TestCaptchaFailure(t *testing.T) {
	serve, id, _ := sessionApp(t)
	id.failure = grpcstatus.Error(codes.InvalidArgument, "图形验证失败，请重试")
	logs := captureLogs(t)
	// 登录和注册使用相同的验证码错误，但不混用凭证字段。
	for action, body := range map[string]string{
		"login":    `{"username":"demo","password":"SECRET_PASS1",` + captchaPayload + `}`,
		"register": `{"username":"demo","password":"SECRET_PASS1","confirmPassword":"SECRET_PASS1",` + captchaPayload + `}`,
	} {
		w := httptest.NewRecorder()
		serve(w, authRequest(action, body))
		if w.Code != 400 || !strings.Contains(w.Body.String(), "图形验证失败，请重试") || len(w.Header().Values("Set-Cookie")) > 0 || strings.Contains(logs.String(), captchaID) || strings.Contains(logs.String(), "SECRET_") {
			t.Fatalf("%s 图形验证错误处理异常，HTTP %d", action, w.Code)
		}
	}
}
