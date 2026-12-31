package logic

import (
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/internal/errtrace"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestReadAvatarOwnership 跨端、跨账号、任意路径和带查询串的键均应在访问存储前拒绝。
func TestReadAvatarOwnership(t *testing.T) {
	const key = "avatars/web/42/abcdef1234567890abcdef1234567890"
	for _, req := range []*pb.ReadAvatarRequest{
		nil, {}, {Client: "web", TargetId: 41, ObjectKey: key}, {Client: "mini", TargetId: 42, ObjectKey: key},
		{Client: "web", TargetId: 42, ObjectKey: key + "?secret"}, {Client: "web", TargetId: 42, ObjectKey: "other/file"},
	} {
		ctx := errtrace.Begin(t.Context())
		got, err := NewReadAvatarLogic(ctx, &svc.ServiceContext{}).ReadAvatar(req)
		if got != nil || status.Code(err) != codes.InvalidArgument || errtrace.FirstReason(ctx) != "avatar_target_invalid" {
			t.Fatal("无效目标在读取之前应被拒绝")
		}
	}
}
