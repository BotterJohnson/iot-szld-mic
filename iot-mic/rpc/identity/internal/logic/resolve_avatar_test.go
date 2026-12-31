package logic

import (
	"strings"
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/internal/errtrace"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestResolveAvatarFailsClosed 无效令牌、来源配置和数据库故障须分开诊断且不回显原文。
func TestResolveAvatarFailsClosed(t *testing.T) {
	const origin = "https://images.example.invalid"
	valid := strings.Repeat("af", 32)
	// 每个场景单独记录固定失败原因，禁止把随机地址放进日志字段。
	for _, sample := range []struct {
		origin, token string
		want          codes.Code
		reason        errtrace.Reason
	}{
		{origin, "synthetic-secret", codes.NotFound, "identity_avatar_token_invalid"},
		{origin, strings.ToUpper(valid), codes.NotFound, "identity_avatar_token_invalid"},
		{origin, "avatars/web/7/" + valid[:32], codes.NotFound, "identity_avatar_token_invalid"},
		{"https://user:secret@example.invalid", valid, codes.Unavailable, "identity_avatar_origin_invalid"},
		{origin, valid, codes.Unavailable, "identity_avatar_db_unavailable"},
	} {
		t.Setenv("IOT_AVATAR_PUBLIC_URL", sample.origin)
		ctx := errtrace.Begin(t.Context())
		result, err := NewResolveAvatarLogic(ctx, &svc.ServiceContext{}).ResolveAvatar(&pb.ResolveAvatarRequest{Token: sample.token})
		if result != nil || status.Code(err) != sample.want || strings.Contains(err.Error(), sample.token) || strings.Contains(err.Error(), "secret") || errtrace.FirstReason(ctx) != sample.reason || errtrace.FirstDetail(ctx) != (errtrace.Detail{}) {
			t.Fatal("头像地址解析须关闭访问并仅保留脱敏原因")
		}
	}
}
