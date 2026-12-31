// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/config"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/docs"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/handler"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/middleware"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/internal/errtrace"
	"go.opentelemetry.io/otel/propagation"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/router"
)

var configFile = flag.String("f", "etc/gateway-api.yaml", "the config file")

// main 启动本地网关并注册两份互相隔离的文档。
func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)
	configureDocker(&c)

	server := newGateway(c, svc.NewServiceContext)
	defer server.Stop()

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}

// newGateway 先初始化日志与追踪，再创建下游客户端。进程内回归只替换客户端。
func newGateway(c config.Config, clients func(config.Config) *svc.ServiceContext) *rest.Server {
	httpx.SetErrorHandlerCtx(status.Error)
	// 默认访问日志在 5xx 时转储请求头和正文，改用下方白名单日志。
	c.Middlewares.Log = false
	files := docs.Handler(c.InternalDocs, c.OpenDocs)
	server := rest.MustNewServer(c.RestConf,
		rest.WithRouter(safeRouter{router.NewRouter()}),
		rest.WithNotFoundHandler(restoreRequest(files.ServeHTTP)))
	server.Use(restoreRequest)
	handler.RegisterHandlers(server, clients(c))
	return server
}

// safeRouter 在框架访问日志和追踪处理前遮蔽未经核验的请求信息。
type safeRouter struct{ httpx.Router }

// originalRequestKey 仅用于业务处理前恢复原始请求头和 URI。
type originalRequestKey struct{}

// Handle 在框架追踪、熔断和限流之前只暴露路由模板，仍由原路由器匹配路径与方法。
func (s safeRouter) Handle(method, path string, h http.Handler) error {
	return s.Router.Handle(method, path, protectRequest(path, h))
}

// SetNotFoundHandler 文档和未知路径有独立的框架追踪链，不经过 server.Use。
func (s safeRouter) SetNotFoundHandler(h http.Handler) {
	s.Router.SetNotFoundHandler(protectRequest("/fallback", h))
}

// protectRequest 隔离框架会记录的请求信息，保留真实 URL、正文、超时和路由参数。
func protectRequest(route string, next http.Handler) http.Handler {
	// 只修改副本，避免影响外层请求或业务读取的原始值。
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ctx := errtrace.Begin(r.Context())
		safe := r.WithContext(context.WithValue(ctx, originalRequestKey{}, r))
		safe.RequestURI = route
		// 未匹配路由的追踪会读取 URL.Path 作为名称，不能带入原始链接和令牌。
		safe.URL = &url.URL{Path: route}
		safe.Header = r.Header.Clone()
		safe.Header.Del("User-Agent")
		safe.Header.Del("X-Forwarded-For")
		// 在框架超时、限流和请求体限制之外观察实际结果，不与业务协程共用状态记录器。
		writer := middleware.NewStatusWriter(w)
		next.ServeHTTP(writer, safe)
		// TraceHandler 已在外层响应头注入追踪信息。超时协程使用独立的缓冲头，不能读取业务请求头。
		ctx = propagation.TraceContext{}.Extract(ctx, propagation.HeaderCarrier(writer.Header()))
		logAccess(ctx, r.Method, route, writer.Status(), time.Since(start))
	})
}

// logAccess 保留历史查询文本，只增加固定诊断字段，未知路径和方法不得带入客户端原文。
func logAccess(ctx context.Context, method, route string, code int, duration time.Duration) {
	switch method {
	case http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch, http.MethodHead, http.MethodOptions, http.MethodTrace, http.MethodConnect:
	default:
		method = "OTHER"
	}
	fields := []logx.LogField{
		logx.Field("event", "http_access"), logx.Field("service", "gateway"),
		logx.Field("method", method), logx.Field("route", route), logx.Field("httpStatus", code),
		logx.Field("durationMs", duration.Milliseconds()),
	}
	reason := status.FailureReason(ctx, code)
	if reason != "" {
		fields = append(fields, logx.Field("reason", reason))
	}
	if methodName := errtrace.FirstMethod(ctx); methodName != "" {
		fields = append(fields, logx.Field("rpcMethod", methodName))
	}
	if detail := errtrace.FirstDetail(ctx); detail != (errtrace.Detail{}) {
		fields = append(fields, logx.Field("detail", detail))
	}
	message := fmt.Sprintf("[HTTP] %s %s %d", method, route, code)
	logger := logx.WithContext(ctx).WithDuration(duration)
	if reason == errtrace.GatewayPanic {
		logger.Errorw(message, fields...)
		return
	}
	logger.Infow(message, fields...)
}

// restoreRequest 保留框架的追踪上下文，业务仍能读取原始凭证、查询串和请求头。
func restoreRequest(next http.HandlerFunc) http.HandlerFunc {
	// 框架恢复逻辑会转储 panic 原文，在其内层统一拦截业务异常。
	return func(w http.ResponseWriter, r *http.Request) {
		writer := middleware.NewStatusWriter(w)
		// 异常时只记录固定信息，已提交的响应不能追加第二份错误正文。
		defer func() {
			if recover() != nil {
				errtrace.RecordFailure(r.Context(), errtrace.GatewayPanic, errtrace.Detail{})
				if !writer.Committed() {
					httpx.ErrorCtx(r.Context(), writer, errors.New("内部错误"))
				}
			}
		}()
		original := r.Context().Value(originalRequestKey{}).(*http.Request)
		req := r.WithContext(r.Context())
		req.RequestURI, req.URL, req.Header = original.RequestURI, original.URL, original.Header
		next(writer, req)
	}
}
