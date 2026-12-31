package location

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"go.opentelemetry.io/otel/trace"
)

// Provider 是独立定位渠道，内部渠道自行根据受信设备主键取定位依据，浏览器不能传入坐标或渠道凭据。
type Provider interface {
	// Locate 发起一次定位，渠道应按请求号去重。
	Locate(ctx context.Context, deviceID int64, requestID, mode string) (*Fix, error)
	// Lookup 只读回查一次已发起的定位，不重新定位和计费。
	Lookup(ctx context.Context, requestID string) (*Fix, error)
}

// Fix 表示定位渠道确认的原始坐标及精度，指针用于区分真实零值和字段缺失。
type Fix struct {
	Longitude        *float64 `json:"longitude"`
	Latitude         *float64 `json:"latitude"`
	CoordinateSystem string   `json:"coordinateSystem"`
	AccuracyM        *float64 `json:"accuracyM"`
	LocatedAt        int64    `json:"locatedAt"`
	Province         string   `json:"province"`
	City             string   `json:"city"`
	District         string   `json:"district"`
	Address          string   `json:"address"`
}

// channel 只与配置中的内部集成服务通信，固定接口、校验证书且禁止重定向。
type channel struct {
	url, token string
	client     *http.Client
}

var errUnknown = errors.New("定位结果待核实")
var errRejected = errors.New("定位渠道明确拒绝")

// internalProvider 只有同时存在安全服务地址和服务端令牌时才允许请求。
func internalProvider(endpoint, token string) Provider {
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || strings.ContainsAny(endpoint, "?#") || strings.TrimSpace(token) == "" || strings.ContainsAny(token, "\r\n") {
		return nil
	}
	// 避免重定向重放已计费请求及跨服务传播凭据。
	rejectRedirect := func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &channel{url: endpoint, token: token, client: &http.Client{Timeout: 700 * time.Millisecond, CheckRedirect: rejectRedirect}}
}

// Locate 限制响应体大小，严格核对渠道回传的请求号及结果，不回显原文。
func (c *channel) Locate(ctx context.Context, deviceID int64, requestID, mode string) (*Fix, error) {
	body, err := json.Marshal(struct {
		DeviceID  string `json:"deviceId"`
		RequestID string `json:"requestId"`
		QueryMode string `json:"queryMode"`
	}{strconv.FormatInt(deviceID, 10), requestID, mode})
	if err != nil {
		return nil, errUnknown
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(body))
	if err != nil {
		return nil, errUnknown
	}
	req.Header.Set("Content-Type", "application/json")
	return c.exchange(ctx, req, requestID)
}

// Lookup 回查只发送原请求号，渠道未明确确认时继续保留待核实状态。
func (c *channel) Lookup(ctx context.Context, requestID string) (*Fix, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.url, nil)
	if err != nil {
		return nil, errUnknown
	}
	req.Header.Set("X-Location-Request-Id", requestID)
	return c.exchange(ctx, req, requestID)
}

// exchange 统一传递内部服务凭据、链路标识和验证结果，避免原始响应进入日志或用户提示。
func (c *channel) exchange(ctx context.Context, req *http.Request, requestID string) (*Fix, error) {
	req.Header.Set("Authorization", "Bearer "+c.token)
	if id := trace.SpanContextFromContext(ctx).TraceID(); id.IsValid() {
		req.Header.Set("X-Trace-Id", id.String())
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, errUnknown
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, errUnknown
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 32769))
	var reply struct {
		RequestID string `json:"requestId"`
		Status    string `json:"status"`
		Fix       *Fix   `json:"fix"`
	}
	if err != nil || len(data) > 32768 || json.Unmarshal(data, &reply) != nil || reply.RequestID != requestID {
		return nil, errUnknown
	}
	if reply.Status == "failed" {
		return nil, errRejected
	}
	if reply.Status != "success" || !reply.Fix.valid() {
		return nil, errUnknown
	}
	return reply.Fix, nil
}

// valid 验证真实定位时间、坐标边界、精度及可存储地址信息，防止缺失值被作为零点。
func (f *Fix) valid() bool {
	if f == nil || f.Longitude == nil || f.Latitude == nil || f.AccuracyM == nil || f.LocatedAt <= 0 || f.LocatedAt > time.Now().Unix() {
		return false
	}
	if f.CoordinateSystem != "GCJ02" && f.CoordinateSystem != "WGS84" && f.CoordinateSystem != "BD09" {
		return false
	}
	if !(math.Abs(*f.Longitude) <= 180 && math.Abs(*f.Latitude) <= 90 && *f.AccuracyM >= 0 && *f.AccuracyM <= 9999999999.99) {
		return false
	}
	for _, v := range []string{f.Province, f.City, f.District, f.Address} {
		if strings.ContainsAny(v, "\x00\r\n") || len(v) > 4096 {
			return false
		}
	}
	return true
}
