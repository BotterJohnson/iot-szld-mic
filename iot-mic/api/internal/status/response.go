package status

import (
	"context"
	"errors"
	"net/http"

	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc/codes"
	grpcstatus "google.golang.org/grpc/status"
)

// 这些固定错误只包含可公开的提示。业务和探活的不可用错误须区分响应结构。
var (
	ErrBadRequest   = errors.New("请求参数错误")
	ErrCaptcha      = errors.New("图形验证失败，请重试")
	ErrUnauthorized = errors.New("未登录或凭证无效")
	ErrForbidden    = errors.New("权限不足")
	ErrNotFound     = errors.New("资源不存在")
	ErrConflict     = errors.New("业务冲突")
	ErrUnavailable  = errors.New("服务暂不可用")
	ErrTimeout      = errors.New("下游服务超时")
)

// Response 统一业务响应的公共字段，具体接口用契约声明的类型填充 Data。
type Response[T any] struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    T      `json:"data"`
	TraceID string `json:"traceId"`
}

// Success 在保留业务结果类型的同时，带回当前请求的追踪号。
func Success[T any](ctx context.Context, data T) Response[T] {
	return Response[T]{Message: "OK", Data: data, TraceID: trace.SpanContextFromContext(ctx).TraceID().String()}
}

// businessError 仅按固定错误或 RPC 状态码分类，避免透传错误中的参数和凭证。
func businessError(err error) (int, string) {
	rpc := grpcstatus.Code(err)
	switch {
	// 仅识别约定的验证码拒绝，不把 RPC 携带的其他描述返回给调用方。
	case errors.Is(err, ErrCaptcha), rpc == codes.InvalidArgument && grpcstatus.Convert(err).Message() == ErrCaptcha.Error():
		return http.StatusBadRequest, ErrCaptcha.Error()
	case errors.Is(err, ErrBadRequest), rpc == codes.InvalidArgument, rpc == codes.OutOfRange:
		return http.StatusBadRequest, ErrBadRequest.Error()
	case errors.Is(err, ErrUnauthorized), rpc == codes.Unauthenticated:
		return http.StatusUnauthorized, ErrUnauthorized.Error()
	case errors.Is(err, ErrForbidden), rpc == codes.PermissionDenied:
		return http.StatusForbidden, ErrForbidden.Error()
	case errors.Is(err, ErrNotFound), rpc == codes.NotFound:
		return http.StatusNotFound, ErrNotFound.Error()
	case errors.Is(err, ErrConflict), rpc == codes.AlreadyExists, rpc == codes.FailedPrecondition, rpc == codes.Aborted:
		return http.StatusConflict, ErrConflict.Error()
	case rpc == codes.ResourceExhausted:
		return http.StatusTooManyRequests, "请求过于频繁，请稍后重试"
	case errors.Is(err, ErrUnavailable), errors.Is(err, context.Canceled), rpc == codes.Unavailable, rpc == codes.Canceled:
		return http.StatusServiceUnavailable, ErrUnavailable.Error()
	case errors.Is(err, ErrTimeout), errors.Is(err, context.DeadlineExceeded), rpc == codes.DeadlineExceeded:
		return http.StatusGatewayTimeout, ErrTimeout.Error()
	default:
		return http.StatusInternalServerError, "内部错误"
	}
}
