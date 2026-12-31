package errtrace_test

import (
	"context"
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/internal/errtrace"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestBusinessStatus 兼容已有 gRPC 调用方的业务文案和附加详情，运行日志只保留状态码。
func TestBusinessStatus(t *testing.T) {
	logs := captureRPC(t)
	original, err := status.New(codes.NotFound, "头像不存在").WithDetails(&pb.AvatarContent{MediaType: "SECRET_DETAIL"})
	if err != nil {
		t.Fatal(err)
	}
	want := original.Err()
	// 用同一错误对象验证拦截器不会重建状态或丢失详情。
	handler := func(context.Context, any) (any, error) { return nil, want }
	intercept := errtrace.UnaryServer(&pb.Platform_ServiceDesc)
	_, got := intercept(rpcContext(), nil, &grpc.UnaryServerInfo{FullMethod: pb.Platform_ReadAvatar_FullMethodName}, handler)
	if got != want || status.Convert(got).Message() != "头像不存在" || len(status.Convert(got).Details()) != 1 {
		t.Fatal("既有合法业务状态被替换")
	}
	if strings.Contains(logs.String(), "头像不存在") || strings.Contains(logs.String(), "SECRET_DETAIL") {
		t.Fatal("状态正文或详情泄露到运行日志")
	}
}
