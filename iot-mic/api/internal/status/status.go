package status

import (
	"context"
	"errors"
	"net/http"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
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

// Error 将探活失败映射为 503，其他错误隐藏内部细节。
func Error(ctx context.Context, err error) (int, any) {
	code, message := http.StatusInternalServerError, "内部错误"
	if errors.Is(err, unavailable) {
		code, message = http.StatusServiceUnavailable, unavailable.Error()
	}
	return code, types.OpenStatus{Code: code, Message: message, TraceId: trace.SpanContextFromContext(ctx).TraceID().String()}
}
