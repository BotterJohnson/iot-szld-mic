package errtrace_test

import (
	"context"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/internal/errtrace"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestReadAvatarPrivacy 头像日志不可包含键、图片字节或原始错误，尾部只允许固定原因。
func TestReadAvatarPrivacy(t *testing.T) {
	logs := captureRPC(t)
	server := errtrace.UnaryServer(&pb.Platform_ServiceDesc)
	info := &grpc.UnaryServerInfo{FullMethod: pb.Platform_ReadAvatar_FullMethodName}
	req := &pb.ReadAvatarRequest{ObjectKey: "SECRET_OBJECT"}
	content := []byte("SECRET_IMAGE")
	// 模拟私有图片读取成功。
	success := func(context.Context, any) (any, error) {
		return &pb.AvatarContent{Content: content, MediaType: "image/png"}, nil
	}
	if _, err := server(rpcContext(), req, info, success); err != nil {
		t.Fatal("读取成功的调用状态不应改变")
	}
	stream := &trailerStream{}
	ctx := grpc.NewContextWithServerTransportStream(rpcContext(), stream)
	// 模拟存储层读取失败，底层文本不能直接作为诊断内容。
	fail := func(ctx context.Context, _ any) (any, error) {
		errtrace.RecordFailure(ctx, "avatar_object_read", errtrace.Detail{})
		return nil, status.Error(codes.Unavailable, "SECRET_READ_ERROR")
	}
	_, err := server(ctx, req, info, fail)
	reasons := stream.trailer.Get("x-failure-reason")
	if status.Code(err) != codes.Unavailable || len(reasons) != 1 || reasons[0] != "avatar_object_read" {
		t.Fatal("读取服务未传递固定失败原因")
	}
	if !strings.Contains(logs.String(), "avatar_object_read") || strings.Contains(logs.String(), "SECRET_") ||
		strings.Contains(logs.String(), base64.StdEncoding.EncodeToString(content)) {
		t.Fatal("头像日志没有记录固定原因或泄露了敏感内容")
	}
}
