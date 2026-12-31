package location

import (
	"errors"
	"io"
	"math"
	"net/http"
	"strings"
	"testing"
)

// locationRoundTrip 仅拦截内部渠道请求，不建立真实网络连接。
type locationRoundTrip func(*http.Request) (*http.Response, error)

// RoundTrip 执行受控断言，返回合成渠道回包。
func (f locationRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// TestLocationProvider 验证渠道请求和只读回查隔离，绝不向网关或浏览器透传原始错误。
func TestLocationProvider(t *testing.T) {
	for _, endpoint := range []string{"http://example.invalid", "https://name@host.invalid", "https://host.invalid?apiKey=SECRET"} {
		if p := internalProvider(endpoint, "secret"); p != nil {
			t.Fatal("非法或含凭据的渠道配置不应启用")
		}
	}
	p := internalProvider("https://location.invalid/start", "secret").(*channel)
	method, body := "POST", `{"requestId":"req-A","status":"success","fix":{"longitude":0,"latitude":0,"coordinateSystem":"WGS84","accuracyM":0,"locatedAt":1750000000}}`
	// 保留服务端令牌和请求号，不允许只读回查变成二次定位。
	p.client.Transport = locationRoundTrip(func(r *http.Request) (*http.Response, error) {
		if r.Method != method || r.Header.Get("Authorization") != "Bearer secret" || r.URL.RawQuery != "" {
			t.Fatal("渠道方法或身份传递不符")
		}
		if method == "GET" {
			if r.Header.Get("X-Location-Request-Id") != "req-A" || r.Body != nil {
				t.Fatal("回查应仅提供原请求号")
			}
		} else {
			payload, _ := io.ReadAll(r.Body)
			if !strings.Contains(string(payload), `"deviceId":"-23"`) || strings.Contains(string(payload), "secret") {
				t.Fatal("定位设备主键不符或凭据进入正文")
			}
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}}, nil
	})
	if fix, err := p.Locate(t.Context(), -23, "req-A", "cell"); err != nil || fix == nil || *fix.Longitude != 0 {
		t.Fatal("有效零值定位被丢弃")
	}
	method = "GET"
	if fix, err := p.Lookup(t.Context(), "req-A"); err != nil || fix == nil {
		t.Fatal("未能回查未决结果")
	}
	for _, invalid := range []string{`{"requestId":"req-B","status":"failed"}`, `{"requestId":"req-A","status":"success","fix":{"locatedAt":1}}`, strings.Repeat("x", 32769)} {
		body = invalid
		if _, err := p.Lookup(t.Context(), "req-A"); !errors.Is(err, errUnknown) {
			t.Fatal("无效回包不应声称定位结果确定")
		}
	}
	body = `{"requestId":"req-A","status":"failed"}`
	if _, err := p.Lookup(t.Context(), "req-A"); !errors.Is(err, errRejected) {
		t.Fatal("未识别明确失败")
	}
}

// TestLocationDistance 同一位置不同坐标系不应误报迁移，跨经线仍按短弧计距。
func TestLocationDistance(t *testing.T) {
	x, y := standardize(116.4102445, 39.9164043, "GCJ02")
	if meters(x, y, 116.404, 39.915) > 3 {
		t.Fatal("GCJ02 近似逆转换异常")
	}
	x, y = standardize(116.4166272, 39.9226996, "BD09")
	if meters(x, y, 116.404, 39.915) > 3 {
		t.Fatal("BD09 近似逆转换异常")
	}
	if math.Abs(meters(-179.99, 0, 179.99, 0)-2223.9) > 1 {
		t.Fatal("跨经线距离不正确")
	}
}
