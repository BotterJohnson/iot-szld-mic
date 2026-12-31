package admin

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"unicode/utf8"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/request"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
)

// endpoint 由业务 Handler 绑定唯一的请求、响应及具体逻辑。
type endpoint[Req, Data any] func(context.Context, int64, *Req) (Data, error)

// Query 只接受契约列出的单值查询参数及路径，不接收正文。
func Query[Req, Data any](s *svc.ServiceContext, action string, keys []string, call endpoint[Req, Data]) http.HandlerFunc {
	return bind(s, action, "", form[Req](keys), call)
}

// Delete 只能从路径和显式声明的查询参数选定对象。
func Delete[Req, Data any](s *svc.ServiceContext, action, resource string, call endpoint[Req, Data], keys ...string) http.HandlerFunc {
	return bind(s, action, resource, form[Req](keys), call)
}

// JSON 仅接收严格 JSON 对象，路径字段用 json:"-" 从正文排除，避免被覆盖。
func JSON[Req, Data any](s *svc.ServiceContext, action, resource string, call endpoint[Req, Data]) http.HandlerFunc {
	var limit int64
	if s != nil {
		limit = s.Config.MaxBytes
	}
	return JSONLimit(s, action, resource, limit, call)
}

// JSONLimit 为私有文件等具有独立正文上限的路由保留同样的身份、严格解码和审计流程。
func JSONLimit[Req, Data any](s *svc.ServiceContext, action, resource string, limit int64, call endpoint[Req, Data]) http.HandlerFunc {
	if limit <= 0 {
		limit = 1 << 20
	}
	// 不在请求间共享解码目标。
	decode := func(r *http.Request, req *Req) error {
		return request.DecodeJSON(r, req, limit)
	}
	return bind(s, action, resource, decode, call)
}

// bind 为静态绑定的动作复用入口处理和响应，具体 RPC 由各自的业务逻辑显式调用。
func bind[Req, Data any](s *svc.ServiceContext, action, resource string, decode func(*http.Request, *Req) error, call endpoint[Req, Data]) http.HandlerFunc {
	// 授权后才解析参数，路径始终独立处理。
	return Protected(s, action, func(w http.ResponseWriter, r *http.Request, p *identity.Profile) {
		var req Req
		if decode(r, &req) != nil || parsePath(r, &req) != nil {
			httpx.ErrorCtx(r.Context(), w, status.ErrBadRequest)
			return
		}
		ctx := r.Context()
		if resource != "" {
			ctx = WithOperation(ctx, p, action, resource, pathvar.Vars(r)["id"])
		}
		data, err := call(ctx, p.UserId, &req)
		if resource != "" {
			RecordOperation(ctx, s.Platform, err)
		}
		if err != nil {
			httpx.ErrorCtx(ctx, w, err)
			return
		}
		httpx.OkJsonCtx(ctx, w, status.Success(ctx, data))
	})
}

// form 仅搜索关键词允许空串，避免 go-zero 将空数字或空布尔值当作未提供。
func form[Req any](keys []string) func(*http.Request, *Req) error {
	// 在按 form 标签解析前拒绝重复值、非法编码和未知参数。
	return func(r *http.Request, req *Req) error {
		if request.NoBody(r) != nil {
			return status.ErrBadRequest
		}
		values, err := url.ParseQuery(r.URL.RawQuery)
		if err != nil {
			return status.ErrBadRequest
		}
		for key, v := range values {
			if !slices.Contains(keys, key) || len(v) != 1 || !utf8.ValidString(v[0]) || v[0] == "" && key != "keyword" {
				return status.ErrBadRequest
			}
		}
		return httpx.ParseForm(r, req)
	}
}

// parsePath 仅用路由中的十进制 id 填充路径字段，不允许查询或正文代替。
func parsePath[Req any](r *http.Request, req *Req) error {
	if raw, ok := pathvar.Vars(r)["id"]; ok {
		if _, err := request.ParseID(raw); err != nil {
			return err
		}
	}
	if httpx.ParsePath(r, req) != nil {
		return status.ErrBadRequest
	}
	return nil
}
