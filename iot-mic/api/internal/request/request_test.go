package request_test

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
)

// TestQueryStringPresence 核对缺省、空串、零和保留前导零的标识符。
func TestQueryStringPresence(t *testing.T) {
	// 用原始参数和期望值区分缺省、空串及数值零。
	for _, tc := range []struct {
		query, want string
		present     bool
	}{
		{"page=1", "", false}, {"sn=", "", true}, {"sn=0", "0", true}, {"sn=000123", "000123", true},
	} {
		r := httptest.NewRequest("GET", "/?"+tc.query, nil)
		value, present, err := request.QueryString(r, "sn")
		if err != nil || value != tc.want || present != tc.present {
			t.Errorf("查询 %q 得到 (%q, %t, %v)", tc.query, value, present, err)
		}
	}
}

// TestQueryStringInvalid 拒绝同名多值、损坏的转义和无效 UTF-8。
func TestQueryStringInvalid(t *testing.T) {
	for _, query := range []string{"sn=1&%73n=2", "sn=1&sn=%xx", "sn=%ff"} {
		r := httptest.NewRequest("GET", "/?"+query, nil)
		if _, _, err := request.QueryString(r, "sn"); err == nil {
			t.Errorf("错误接受查询 %q", query)
		}
	}
}

// TestQueryStringBody 防止正文冒充查询串，未知长度的非空正文也要拒绝。
func TestQueryStringBody(t *testing.T) {
	for _, size := range []int64{4, -1} {
		r := httptest.NewRequest("GET", "/?sn=1", strings.NewReader("sn=2"))
		r.ContentLength = size
		if _, _, err := request.QueryString(r, "sn"); err == nil {
			t.Errorf("接受了长度为 %d 的正文", size)
		}
	}
}

// input 是严格 JSON 解码测试使用的请求正文。
type input struct {
	SN    *string `json:"sn"`
	Count *int    `json:"count"`
}

// TestDecodeJSONPresence 用指针区分未传、空串与零，复用目标时也不保留旧值。
func TestDecodeJSONPresence(t *testing.T) {
	var dst input
	for _, body := range []string{`{"sn":"","count":0}`, `{}`} {
		r := httptest.NewRequest("POST", "/", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json; charset=utf-8")
		if err := request.DecodeJSON(r, &dst, int64(len(body))); err != nil {
			t.Fatal(err)
		}
		if body == "{}" {
			if dst.SN != nil || dst.Count != nil {
				t.Fatal("缺省字段保留了旧值")
			}
		} else if dst.SN == nil || *dst.SN != "" || dst.Count == nil || *dst.Count != 0 {
			t.Fatal("空串或零值丢失")
		}
	}
}

// TestDecodeJSONContract 拒绝未知、重复、空指针、格式不符或多份输入，不返回部分结果。
func TestDecodeJSONContract(t *testing.T) {
	for i, body := range []string{"", "null", "[]", "{", "{}{}",
		`{"sn":1}`, `{"sn":"1","\u0073n":"2"}`, `{"sn":"1","SN":"2"}`,
		`{"count":null}`, `{"sn":"1","extra":1}`, `{"sn":"1","count":"2"}`} {
		r := httptest.NewRequest("POST", "/", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		var dst input
		if err := request.DecodeJSON(r, &dst, 100); err != status.ErrBadRequest || dst != (input{}) {
			t.Errorf("第 %d 项未按契约拒绝", i)
		}
	}
}

// TestDecodeJSONLimit 验证未知长度和声明长度都无法绕过实际字节限制。
func TestDecodeJSONLimit(t *testing.T) {
	for _, size := range []int64{-1, 2} {
		r := httptest.NewRequest("POST", "/", strings.NewReader("{}"))
		r.Header.Set("Content-Type", "application/json")
		r.ContentLength = size
		if err := request.DecodeJSON(r, new(input), 1); err != status.ErrBadRequest {
			t.Errorf("未拒绝超限输入，声明长度 %d", size)
		}
	}
}

// TestDecodeJSONSource 纯 JSON 契约不允许查询串或含糊的媒体类型。
func TestDecodeJSONSource(t *testing.T) {
	// 按查询串和正文格式核验参数来源。
	for i, tc := range []struct {
		path  string
		types []string
	}{
		{"/?sn=1", []string{"application/json"}},
		{"/", nil},
		{"/", []string{"text/plain"}},
		{"/", []string{"application/json", "application/json"}},
		{"/", []string{"application/json; charset=gbk"}},
	} {
		r := httptest.NewRequest("POST", tc.path, strings.NewReader(`{"sn":"2"}`))
		r.Header["Content-Type"] = tc.types
		if err := request.DecodeJSON(r, new(input), 100); err != status.ErrBadRequest {
			t.Errorf("未拒绝第 %d 项", i)
		}
	}
}
