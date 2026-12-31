package status

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc/codes"
	grpcstatus "google.golang.org/grpc/status"
)

// requestContext 提供已知的请求追踪号，便于核对响应与入口能否关联。
func requestContext() context.Context {
	return trace.ContextWithSpanContext(context.Background(), trace.NewSpanContext(trace.SpanContextConfig{
		TraceID: trace.TraceID{1}, SpanID: trace.SpanID{2},
	}))
}

// TestBusinessError 验证网关拒绝按固定错误分类，并丢弃包装错误中的敏感内容。
func TestBusinessError(t *testing.T) {
	// 固定错误应映射到契约声明的状态与提示。
	for _, tc := range []struct {
		err  error
		code int
		msg  string
	}{
		{ErrBadRequest, 400, "请求参数错误"},
		{ErrUnauthorized, 401, "未登录或凭证无效"},
		{ErrForbidden, 403, "权限不足"},
		{ErrNotFound, 404, "资源不存在"},
		{ErrConflict, 409, "业务冲突"},
		{ErrUnavailable, 503, "服务暂不可用"},
		{ErrTimeout, 504, "下游服务超时"},
		{errors.New("未知异常"), 500, "内部错误"},
	} {
		checkError(t, tc.err, tc.code, tc.msg)
	}
}

// TestRPCError 验证网关只根据下游状态码分类，不透出 RPC 原始错误和凭证。
func TestRPCError(t *testing.T) {
	// 按下游错误类别核验公开的 HTTP 状态和文案。
	for _, tc := range []struct {
		rpc  codes.Code
		code int
		msg  string
	}{
		{codes.InvalidArgument, 400, "请求参数错误"},
		{codes.OutOfRange, 400, "请求参数错误"},
		{codes.Unauthenticated, 401, "未登录或凭证无效"},
		{codes.PermissionDenied, 403, "权限不足"},
		{codes.NotFound, 404, "资源不存在"},
		{codes.AlreadyExists, 409, "业务冲突"},
		{codes.FailedPrecondition, 409, "业务冲突"},
		{codes.Aborted, 409, "业务冲突"},
		{codes.ResourceExhausted, 429, "请求过于频繁，请稍后重试"},
		{codes.Unavailable, 503, "服务暂不可用"},
		{codes.Canceled, 503, "服务暂不可用"},
		{codes.DeadlineExceeded, 504, "下游服务超时"},
		{codes.Internal, 500, "内部错误"},
		{codes.Unknown, 500, "内部错误"},
	} {
		checkError(t, grpcstatus.Error(tc.rpc, "password=fake-password"), tc.code, tc.msg)
	}
}

// TestContextError 验证在 RPC 返回状态前已取消或超时的调用也能正确分类。
func TestContextError(t *testing.T) {
	checkError(t, context.Canceled, 503, "服务暂不可用")
	checkError(t, context.DeadlineExceeded, 504, "下游服务超时")
}

// checkError 核对 HTTP 状态及完整错误响应，避免暴露凭证或混入探活字段。
func checkError(t *testing.T, cause error, code int, message string) {
	t.Helper()
	got, resp := Error(requestContext(), fmt.Errorf("token=fake-secret: %w", cause))
	body, err := json.Marshal(resp)
	if err != nil {
		t.Fatal(err)
	}
	want := fmt.Sprintf(`{"code":%d,"message":%q,"data":null,"traceId":"01000000000000000000000000000000"}`, code, message)
	if got != code || string(body) != want {
		t.Errorf("%v 应返回 %d %s，实际为 %d %s", cause, code, want, got, body)
	}
}

// TestSuccess 验证业务数据保留具体类型和前导零，响应包含当前请求追踪号。
func TestSuccess(t *testing.T) {
	// 测试用设备只保留有前导零的序列号。
	type device struct {
		SN string `json:"sn"`
	}
	resp := Success(requestContext(), device{SN: "000123"})
	if resp.Data.SN != "000123" {
		t.Fatal("设备编号丢失前导零")
	}
	body, err := json.Marshal(resp)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != `{"code":0,"message":"OK","data":{"sn":"000123"},"traceId":"01000000000000000000000000000000"}` {
		t.Fatalf("业务成功响应不符合契约: %s", body)
	}
}
