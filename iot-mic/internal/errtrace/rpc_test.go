package errtrace_test

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/internal/errtrace"
	identitypb "github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
	"github.com/zeromicro/go-zero/core/logx"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// trailerStream 只捕获 gRPC 服务端实际写入的尾部元数据。
type trailerStream struct {
	grpc.ServerTransportStream
	trailer metadata.MD
}

// SetTrailer 保留实际传输的字段，客户端测试只接收这些字段。
func (s *trailerStream) SetTrailer(md metadata.MD) error { s.trailer = md; return nil }

// rpcContext 为本地拦截器测试建立固定的 OpenTelemetry 追踪上下文。
func rpcContext() context.Context {
	span := trace.NewSpanContext(trace.SpanContextConfig{TraceID: trace.TraceID{1, 2, 3}, SpanID: trace.SpanID{9}})
	return errtrace.Begin(trace.ContextWithSpanContext(context.Background(), span))
}

// captureRPC 捕获真实 logx 输出，当前用例结束后还原全局写入器。
func captureRPC(t *testing.T) *bytes.Buffer {
	t.Helper()
	var logs bytes.Buffer
	old := logx.Reset()
	logx.SetWriter(logx.NewWriter(&logs))
	// 用例结束后不再拦截其他包的日志。
	t.Cleanup(func() { logx.SetWriter(old) })
	return &logs
}

// TestRPCFailure 验证多个下游按实际方法记日志，首因只绑定最终返回的错误。
func TestRPCFailure(t *testing.T) {
	logs := captureRPC(t)
	ctx := rpcContext()
	server := errtrace.UnaryServer(&pb.Platform_ServiceDesc)
	client := errtrace.UnaryClient(&pb.Platform_ServiceDesc)
	// 模拟一次实际 gRPC 传输，明确隔离服务端上下文并仅复制 trailer。
	invoke := func(_ context.Context, method string, req, reply any, _ *grpc.ClientConn, opts ...grpc.CallOption) error {
		stream := &trailerStream{}
		remote := grpc.NewContextWithServerTransportStream(rpcContext(), stream)
		// 仅保存原因枚举和尺寸，原始错误、输入和输出都不可写入日志。
		handle := func(ctx context.Context, _ any) (any, error) {
			if method == pb.Platform_ReadAvatar_FullMethodName {
				return nil, status.Error(codes.NotFound, "SECRET_READ")
			}
			errtrace.RecordFailure(ctx, errtrace.AvatarSideLimit, errtrace.Detail{Width: 9200, Format: "png"})
			return nil, status.Error(codes.InvalidArgument, "SECRET_ERROR")
		}
		_, err := server(remote, req, &grpc.UnaryServerInfo{FullMethod: method}, handle)
		for _, opt := range opts {
			if trailer, ok := opt.(grpc.TrailerCallOption); ok {
				*trailer.TrailerAddr = stream.trailer
			}
		}
		return err
	}
	_ = client(ctx, pb.Platform_ReadAvatar_FullMethodName, "SECRET_INPUT", "SECRET_REPLY", nil, invoke)
	err := client(ctx, pb.Platform_StoreAvatar_FullMethodName, "SECRET_INPUT", "SECRET_REPLY", nil, invoke)
	if errtrace.FirstReason(ctx) != "" || status.Code(err) != codes.InvalidArgument {
		t.Fatal("先前已处理的失败污染请求或 RPC 错误码变化")
	}
	errtrace.RecordRPCFailure(ctx, err)
	if errtrace.FirstReason(ctx) != errtrace.AvatarSideLimit || errtrace.FirstMethod(ctx) != pb.Platform_StoreAvatar_FullMethodName {
		t.Fatal("未取得真正失败方法的业务原因")
	}
	for _, fragment := range []string{"rpc_server", "rpc_client", "rpcCode", "rpcMethod", "durationMs", "InvalidArgument", "avatar_side_limit", "9200", "01020300000000000000000000000000", pb.Platform_ReadAvatar_FullMethodName, pb.Platform_StoreAvatar_FullMethodName} {
		if !strings.Contains(logs.String(), fragment) {
			t.Fatalf("日志缺少 %s", fragment)
		}
	}
	if strings.Contains(logs.String(), "SECRET_") {
		t.Fatal("日志含业务数据或原始错误")
	}
}

// TestCaptchaStatus 保留网关按 gRPC 状态识别的固定验证码提示，日志仍不得包含描述。
func TestCaptchaStatus(t *testing.T) {
	logs := captureRPC(t)
	const message = "图形验证失败，请重试"
	// 模拟身份服务的固定业务提示。
	invoke := func(context.Context, string, any, any, *grpc.ClientConn, ...grpc.CallOption) error {
		return status.Error(codes.InvalidArgument, message)
	}
	call := errtrace.UnaryClient(&identitypb.Identity_ServiceDesc)
	err := call(rpcContext(), identitypb.Identity_Login_FullMethodName, nil, nil, nil, invoke)
	if status.Convert(err).Message() != message || strings.Contains(logs.String(), message) {
		t.Fatal("验证码固定提示语义改变或写入日志")
	}
}

// TestRPCUntrusted 验证不可信的元数据、异常和无协议错误都不能成为日志或外部报错。
func TestRPCUntrusted(t *testing.T) {
	logs := captureRPC(t)
	server := errtrace.UnaryServer(&pb.Platform_ServiceDesc)
	client := errtrace.UnaryClient(&pb.Platform_ServiceDesc)
	// 模拟非业务方法中的未分类错误和异常。
	for _, crash := range []bool{false, true} {
		// 异常分支携带伪造的私密值。
		fail := func(context.Context, any) (any, error) {
			if crash {
				panic("SECRET_PANIC")
			}
			return nil, errors.New("SECRET_INTERNAL")
		}
		_, err := server(rpcContext(), nil, &grpc.UnaryServerInfo{FullMethod: "/SECRET_METHOD"}, fail)
		if status.Code(err) != codes.Internal || strings.Contains(err.Error(), "SECRET_") {
			t.Fatal("意外错误或异常原文被透传")
		}
	}
	for _, vals := range [][]string{{"SECRET_FAKE"}, {"avatar_side_limit", "avatar_empty"}, {"gateway_internal"}, {"avatar_side_limit"}} {
		ctx := rpcContext()
		// 模拟未知、重复或不属于此方法的原因，不应覆盖超时状态。
		fake := func(_ context.Context, _ string, _, _ any, _ *grpc.ClientConn, opts ...grpc.CallOption) error {
			for _, option := range opts {
				if o, ok := option.(grpc.TrailerCallOption); ok {
					*o.TrailerAddr = metadata.MD{"x-failure-reason": vals}
				}
			}
			return context.DeadlineExceeded
		}
		err := client(ctx, pb.Platform_Check_FullMethodName, nil, nil, nil, fake)
		errtrace.RecordRPCFailure(ctx, err)
		if !errors.Is(err, context.DeadlineExceeded) || errtrace.FirstReason(ctx) != errtrace.RPCTimeout {
			t.Fatal("超时语义丢失或伪造元数据进入诊断")
		}
	}
	if strings.Contains(logs.String(), "SECRET_") {
		t.Fatal("原始失败或伪造字段写入日志")
	}
}
