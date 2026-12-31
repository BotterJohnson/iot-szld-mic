package status

import (
	"context"
	"errors"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/internal/errtrace"
	"go.opentelemetry.io/otel/trace"
)

var unavailable = errors.New("服务暂不可用")

// Internal 为健康检查填入当前 HTTP 请求的追踪标识。
func Internal(ctx context.Context, ready bool) (*types.InternalStatus, error) {
	if !ready {
		return nil, unavailable
	}
	return &types.InternalStatus{Message: "OK", Ready: true, TraceId: trace.SpanContextFromContext(ctx).TraceID().String()}, nil
}

// Public 只复制允许公开的字段，不暴露服务名与底层连接信息。
func Public(ctx context.Context, ready bool) (*types.OpenStatus, error) {
	r, err := Internal(ctx, ready)
	if err != nil {
		return nil, err
	}
	return &types.OpenStatus{Message: r.Message, Ready: r.Ready, TraceId: r.TraceId}, nil
}

// Error 适配 httpx 的全局错误处理，探活保留 ready 字段，业务错误固定返回空数据。
func Error(ctx context.Context, err error) (int, any) {
	// 操作审计与 HTTP 响应可能分别分类同一错误，只保留首因，不在这里重复记日志。
	errtrace.RecordRPCFailure(ctx, err)
	traceID := trace.SpanContextFromContext(ctx).TraceID().String()
	if errors.Is(err, unavailable) {
		return http.StatusServiceUnavailable, types.OpenStatus{
			Code: http.StatusServiceUnavailable, Message: unavailable.Error(), TraceId: traceID,
		}
	}
	code, message := businessError(err)
	return code, Response[*struct{}]{Code: code, Message: message, TraceID: traceID}
}

// FailureReason 优先使用实际失败点的白名单原因，框架提前拒绝时按最终 HTTP 状态归类。
func FailureReason(ctx context.Context, code int) errtrace.Reason {
	if reason := errtrace.FirstReason(ctx); reason != "" {
		return reason
	}
	switch code {
	case http.StatusBadRequest:
		return errtrace.GatewayBadRequest
	case http.StatusUnauthorized:
		return errtrace.GatewayUnauthorized
	case http.StatusForbidden:
		return errtrace.GatewayForbidden
	case http.StatusNotFound:
		return errtrace.GatewayNotFound
	case http.StatusConflict:
		return errtrace.GatewayConflict
	case http.StatusRequestEntityTooLarge:
		return errtrace.GatewayTooLarge
	case http.StatusTooManyRequests:
		return errtrace.GatewayLimited
	case http.StatusServiceUnavailable:
		return errtrace.GatewayUnavailable
	case http.StatusGatewayTimeout:
		return errtrace.GatewayTimeout
	}
	if code >= 500 {
		return errtrace.GatewayInternal
	}
	if code >= 400 {
		return errtrace.GatewayBadRequest
	}
	return ""
}
