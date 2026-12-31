package middleware

import (
	"bufio"
	"context"
	"net"
	"net/http"
	"regexp"
	"strings"
	"sync/atomic"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/zeromicro/go-zero/rest/httpx"
	"go.opentelemetry.io/otel/trace"
)

// Principal 只携带经管理端授权能力核验的主体标识。
type Principal struct {
	ID string
}

// accessKey 限定本包写入的授权上下文。
type accessKey struct{}

// requestAccess 保存单个请求的可信主体、首次分派目标和已提交的实际变更。
type requestAccess struct {
	principal Principal
	target    atomic.Pointer[string]
	change    atomic.Pointer[identity.AdminChange]
}

// PrincipalFrom 只读取本包写入的可信身份。
func PrincipalFrom(ctx context.Context) (Principal, bool) {
	access, ok := ctx.Value(accessKey{}).(*requestAccess)
	if !ok {
		return Principal{}, false
	}
	return access.principal, true
}

// MarkDispatch 在参数校验通过、发起下游调用前记录首个目标类别。
// 只传固定的服务名，不传请求值、设备编号或路径；并发分派只保留一次。
func MarkDispatch(ctx context.Context, target string) {
	if access, ok := ctx.Value(accessKey{}).(*requestAccess); ok && target != "" {
		access.target.CompareAndSwap(nil, &target)
	}
}

// MarkAdminChange 仅接受写入 RPC 成功返回的脱敏差异，不能根据请求值猜测结果。
func MarkAdminChange(ctx context.Context, change *identity.AdminChange) {
	if access, ok := ctx.Value(accessKey{}).(*requestAccess); ok && change != nil {
		access.change.CompareAndSwap(nil, change)
	}
}

// AdminChange 供持久审计读取本次真实变更，普通访问日志不包含这些字段。
func AdminChange(ctx context.Context) *identity.AdminChange {
	if access, ok := ctx.Value(accessKey{}).(*requestAccess); ok {
		return access.change.Load()
	}
	return nil
}

// AuditEvent 的 Forwarded 表示已发起业务调用，不能据此断定下游执行成功。
type AuditEvent struct {
	ActorID   string
	Action    string
	Target    string
	TraceID   string
	Status    int
	Forwarded bool
}

// 仅接受 RFC 6750 第 2.1 节规定的单份凭证，令牌本身区分大小写。
var bearer = regexp.MustCompile(`^(?i:Bearer) +([a-zA-Z0-9._~+/-]+=*)$`)

// Require 为管理端路由绑定固定动作，由授权服务同时核验凭证与动作。
func Require(action string, authorize func(context.Context, string, string) (Principal, error), audit func(AuditEvent)) func(http.HandlerFunc) http.HandlerFunc {
	// 路由注册时绑定处理器，每次请求单独核验身份。
	return func(next http.HandlerFunc) http.HandlerFunc {
		// 审计事件仅在当前请求内累积，不保存凭证、请求参数或原始错误。
		return func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			if audit == nil {
				httpx.ErrorCtx(ctx, w, status.ErrUnavailable)
				return
			}
			out := NewStatusWriter(w)
			var access requestAccess
			event := AuditEvent{Action: action, TraceID: trace.SpanContextFromContext(ctx).TraceID().String()}
			// 未提交响应就异常退出时记 500，异常本身仍交给外层恢复。
			defer func() {
				if target := access.target.Load(); target != nil {
					event.Forwarded, event.Target = true, *target
				}
				if out.Committed() {
					event.Status = out.Status()
				} else if event.Status == 0 {
					event.Status = http.StatusInternalServerError
				}
				audit(event)
			}()
			principal, err := checkAccess(r, action, authorize)
			if err != nil {
				if err == status.ErrUnauthorized {
					out.Header().Set("WWW-Authenticate", "Bearer")
				}
				httpx.ErrorCtx(ctx, out, err)
				return
			}
			access.principal = principal
			event.ActorID = principal.ID
			next(out, r.WithContext(context.WithValue(ctx, accessKey{}, &access)))
			event.Status = out.Status()
		}
	}
}

// BearerToken 仅提取单个合法格式的凭证，凭据是否有效仍由身份服务判断。
func BearerToken(r *http.Request) (string, error) {
	values := r.Header.Values("Authorization")
	if len(values) != 1 {
		return "", status.ErrUnauthorized
	}
	match := bearer.FindStringSubmatch(values[0])
	if match == nil {
		return "", status.ErrUnauthorized
	}
	return match[1], nil
}

// checkAccess 只接受授权服务明确核准的主体。异常返回中的主体一律丢弃。
func checkAccess(r *http.Request, action string, authorize func(context.Context, string, string) (Principal, error)) (Principal, error) {
	token, err := BearerToken(r)
	if err != nil {
		return Principal{}, err
	}
	if strings.TrimSpace(action) == "" {
		return Principal{}, status.ErrForbidden
	}
	if authorize == nil {
		return Principal{}, status.ErrUnavailable
	}
	p, err := authorize(r.Context(), token, action)
	if err != nil {
		// 复用统一的 RPC 错误分类，授权服务的非预期结果按不可用处理。
		code, _ := status.Error(r.Context(), err)
		switch code {
		case http.StatusUnauthorized:
			return Principal{}, status.ErrUnauthorized
		case http.StatusForbidden:
			return Principal{}, status.ErrForbidden
		case http.StatusGatewayTimeout:
			return Principal{}, status.ErrTimeout
		default:
			return Principal{}, status.ErrUnavailable
		}
	}
	if strings.TrimSpace(p.ID) == "" {
		return Principal{}, status.ErrUnavailable
	}
	return p, nil
}

// StatusWriter 供访问日志和动作审计观察最终状态，不复制响应正文。
type StatusWriter struct {
	http.ResponseWriter
	code int
}

// NewStatusWriter 在两层中间件直接相邻时复用同一个状态记录器。
func NewStatusWriter(w http.ResponseWriter) *StatusWriter {
	if writer, ok := w.(*StatusWriter); ok {
		return writer
	}
	return &StatusWriter{ResponseWriter: w}
}

// Status 按 HTTP 默认规则将未显式写入的响应记为 200。
func (w *StatusWriter) Status() int {
	if !w.Committed() {
		return http.StatusOK
	}
	return w.code
}

// Committed 用于异常恢复时判断能否再写错误响应。
func (w *StatusWriter) Committed() bool {
	return w.code != 0
}

// WriteHeader 只记录首个最终状态，允许先发送临时响应。
func (w *StatusWriter) WriteHeader(code int) {
	w.ResponseWriter.WriteHeader(code)
	if !w.Committed() && (code >= 200 || code == http.StatusSwitchingProtocols) {
		w.code = code
	}
}

// Write 保留底层对首段正文的类型识别并记录隐式提交。
func (w *StatusWriter) Write(data []byte) (int, error) {
	n, err := w.ResponseWriter.Write(data)
	w.code = w.Status()
	return n, err
}

// Unwrap 允许标准库控制器继续访问底层响应能力。
func (w *StatusWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

// Flush 保留 go-zero 流式响应使用的刷新接口。
func (w *StatusWriter) Flush() {
	_ = w.FlushError()
}

// FlushError 让标准库控制器获得底层刷新结果。
func (w *StatusWriter) FlushError() error {
	err := http.NewResponseController(w.ResponseWriter).Flush()
	if err == nil {
		w.code = w.Status()
	}
	return err
}

// Hijack 转交底层接管连接的请求，接管后不能再写 HTTP 错误。
func (w *StatusWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	conn, buffer, err := http.NewResponseController(w.ResponseWriter).Hijack()
	if err == nil {
		w.code = w.Status()
	}
	return conn, buffer, err
}

// Push 转发底层支持的 HTTP/2 推送。
func (w *StatusWriter) Push(target string, opts *http.PushOptions) error {
	if pusher, ok := w.ResponseWriter.(http.Pusher); ok {
		return pusher.Push(target, opts)
	}
	return http.ErrNotSupported
}
