package errtrace

import (
	"context"
	"errors"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// reasonKey 只传输白名单原因，不传图片详情、原始错误或请求值。
const reasonKey = "x-failure-reason"

// callError 将诊断信息绑定到具体返回错误，避免并发调用或已处理的失败污染首因。
type callError struct {
	error
	cause failure
}

// Unwrap 保留 errors.Is 和 gRPC 状态码的既有行为。
func (e *callError) Unwrap() error { return e.error }

// GRPCStatus 保留原始 gRPC 状态，防止包装后把带前缀的 Error 文本当成验证码业务提示。
func (e *callError) GRPCStatus() *status.Status { return status.Convert(e.error) }

// RecordRPCFailure 只有最终向上返回的错误才参与首因记录，其他调用仍各自记录日志。
func RecordRPCFailure(ctx context.Context, err error) {
	var e *callError
	if errors.As(err, &e) {
		remember(ctx, e.cause)
	}
}

// rpcCode 兼容直接返回的上下文错误，未知错误统一按内部故障处理。
func rpcCode(err error) codes.Code {
	if err == nil {
		return codes.OK
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return codes.DeadlineExceeded
	}
	if errors.Is(err, context.Canceled) {
		return codes.Canceled
	}
	code := status.Code(err)
	if code == codes.Unknown || code == codes.OK || code > codes.Unauthenticated {
		return codes.Internal
	}
	return code
}

// fallback 当服务端未提供业务原因时，按 gRPC 状态选择固定诊断码。
func fallback(code codes.Code) Reason {
	switch code {
	case codes.OK:
		return ""
	case codes.InvalidArgument, codes.OutOfRange:
		return RPCInvalid
	case codes.Unauthenticated:
		return RPCUnauthenticated
	case codes.PermissionDenied:
		return RPCForbidden
	case codes.NotFound:
		return RPCNotFound
	case codes.Aborted, codes.AlreadyExists, codes.FailedPrecondition:
		return RPCConflict
	case codes.ResourceExhausted:
		return RPCLimited
	case codes.Canceled:
		return RPCCanceled
	case codes.DeadlineExceeded:
		return RPCTimeout
	case codes.Unavailable:
		return RPCUnavailable
	default:
		return RPCInternal
	}
}

// safeMethod 只返回 goctl 生成的服务和方法，不把外部提供的路径写进日志。
func safeMethod(desc *grpc.ServiceDesc, method string) string {
	for _, m := range desc.Methods {
		if "/"+desc.ServiceName+"/"+m.MethodName == method {
			return method
		}
	}
	return ""
}

// logRPC 只记录静态方法、状态、耗时和选定的脱敏字段，追踪号由 logx 从上下文读取。
func logRPC(ctx context.Context, event, method string, code codes.Code, start time.Time, cause failure) {
	fields := []logx.LogField{
		logx.Field("rpcMethod", method), logx.Field("rpcCode", code.String()),
		logx.Field("durationMs", time.Since(start).Milliseconds()), logx.Field("reason", cause.reason),
	}
	if cause.detail != (Detail{}) {
		fields = append(fields, logx.Field("detail", cause.detail))
	}
	if code != codes.OK {
		logx.WithContext(ctx).Errorw(event, fields...)
		return
	}
	logx.WithContext(ctx).Infow(event, fields...)
}

// UnaryServer 保留合法业务状态的文案和详情，只在诊断日志中使用固定分类。
func UnaryServer(desc *grpc.ServiceDesc) grpc.UnaryServerInterceptor {
	// 一个调用独享一个首因，避免相邻请求互相影响。
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handle grpc.UnaryHandler) (out any, err error) {
		start := time.Now()
		ctx = Begin(ctx)
		method := safeMethod(desc, info.FullMethod)
		// 在 go-zero 默认恢复逻辑之前截断可能带有用户输入的 panic。
		defer func() {
			if recover() != nil {
				RecordFailure(ctx, RPCPanic, Detail{})
				out, err = nil, status.Error(codes.Internal, "Internal")
			}
			code := rpcCode(err)
			var cause failure
			if err != nil {
				RecordRPCFailure(ctx, err)
				cause = first(ctx)
				if cause.reason == "" {
					cause.reason = fallback(code)
				}
				if platformMethod(method) && platformReason(cause.reason) {
					_ = grpc.SetTrailer(ctx, metadata.Pairs(reasonKey, string(cause.reason)))
				}
				// 未分类错误和无效状态不可透传。已约定的 gRPC 错误对象原样交回框架。
				if st, ok := status.FromError(err); !ok || st.Code() != code {
					err = status.Error(code, code.String())
				}
			}
			logRPC(ctx, "rpc_server", method, code, start, cause)
		}()
		return handle(ctx, req)
	}
}

// platformMethod 只允许已声明的图片操作接收和发送平台图片原因。
func platformMethod(method string) bool {
	return method == "/platform.Platform/StoreAvatar" || method == "/platform.Platform/ReadAvatar"
}

// UnaryClient 逐次记录下游结果，按方法校验唯一的 trailer 原因，不采信调用方的元数据。
func UnaryClient(desc *grpc.ServiceDesc) grpc.UnaryClientInterceptor {
	// 同一业务中的串行和并行 RPC 各自保留独立结果。
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoke grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		start := time.Now()
		var trailer metadata.MD
		err := invoke(ctx, method, req, reply, cc, append(opts, grpc.Trailer(&trailer))...)
		code := rpcCode(err)
		method = safeMethod(desc, method)
		cause := failure{method: method, reason: fallback(code)}
		if values := trailer.Get(reasonKey); err != nil && platformMethod(method) && len(values) == 1 && platformReason(Reason(values[0])) {
			cause.reason = Reason(values[0])
		}
		logRPC(ctx, "rpc_client", method, code, start, cause)
		if err != nil {
			return &callError{error: err, cause: cause}
		}
		return nil
	}
}
