// Package request 保留契约参数的来源、原始字符串及是否提供的信息。
package request

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
)

// QueryString 供无正文 GET 契约读取单值参数，显式空串也算已提供。
func QueryString(r *http.Request, name string) (value string, present bool, err error) {
	if r.Method != http.MethodGet || NoBody(r) != nil {
		return "", false, status.ErrBadRequest
	}
	query, err := url.ParseQuery(r.URL.RawQuery)
	values := query[name]
	if err != nil || len(values) > 1 || (len(values) == 1 && !utf8.ValidString(values[0])) {
		return "", false, status.ErrBadRequest
	}
	if len(values) == 0 {
		return "", false, nil
	}
	return values[0], true, nil
}

// DecodeJSON 仅供不接收查询参数、字段不允许 null 的 JSON 对象契约使用。
// 目标应为契约结构体，用指针字段区分缺省、空串与零值。
func DecodeJSON[T any](r *http.Request, dst *T, maxBytes int64) error {
	if r.Body == nil || r.ContentLength > maxBytes || maxBytes <= 0 || dst == nil {
		return status.ErrBadRequest
	}
	if r.URL.RawQuery != "" || len(r.Header.Values("Content-Type")) != 1 {
		return status.ErrBadRequest
	}
	media, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" {
		return status.ErrBadRequest
	}
	if charset, ok := params["charset"]; ok && !strings.EqualFold(charset, "utf-8") {
		return status.ErrBadRequest
	}
	body, err := io.ReadAll(http.MaxBytesReader(nil, r.Body, maxBytes))
	if err != nil {
		return status.ErrBadRequest
	}
	// 默认解码会把 null 与未传都映射为 nil，逐个检查令牌以免混淆。
	dec := jsontext.NewDecoder(bytes.NewReader(body))
	if dec.PeekKind() != jsontext.KindBeginObject {
		return status.ErrBadRequest
	}
	for {
		token, err := dec.ReadToken()
		if err == io.EOF {
			break
		}
		if err != nil || token.Kind() == jsontext.KindNull {
			return status.ErrBadRequest
		}
	}
	var decoded T
	if json.Unmarshal(body, &decoded, json.RejectUnknownMembers(true)) != nil {
		return status.ErrBadRequest
	}
	*dst = decoded
	return nil
}

// NoParameters 拒绝无参动作中混入的查询串或正文，未知长度时最多读取一个字节。
func NoParameters(r *http.Request) error {
	if r.URL.RawQuery != "" {
		return status.ErrBadRequest
	}
	return NoBody(r)
}

// NoBody 供无正文契约检查请求，无论声明了长度还是使用分块传输。
func NoBody(r *http.Request) error {
	if r.ContentLength > 0 {
		return status.ErrBadRequest
	}
	if r.Body != nil && r.Body != http.NoBody {
		var b [1]byte
		if _, err := io.ReadFull(r.Body, b[:]); err != io.EOF {
			return status.ErrBadRequest
		}
	}
	return nil
}
