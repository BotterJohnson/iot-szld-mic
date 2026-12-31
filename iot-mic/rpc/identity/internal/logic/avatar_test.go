package logic

import (
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestAvatarTarget 本人只走 Web 入口，显式零值和指向自己的目标仍须按管理动作授权。
func TestAvatarTarget(t *testing.T) {
	zero, self := int64(0), int64(-1)
	for _, test := range []struct {
		target *int64
		client string
		write  bool
		want   int64
		action string
	}{
		{nil, "web", false, -1, "account.view"},
		{nil, "web", true, -1, "account.view"},
		{&zero, "mini", false, 0, "user.read"},
		{&zero, "mini", true, 0, "user.update"},
		{&self, "web", true, -1, "user.update"},
	} {
		id, action, err := avatarTarget(self, test.target, test.client, test.write)
		if err != nil || id != test.want || action != test.action {
			t.Fatalf("头像权限选择错误 %d %s %v", id, action, err)
		}
	}
}

// TestAvatarRejectsInvalidRequests 在发生数据库读取前拒绝跨入口本人请求和非平台头像键。
func TestAvatarRejectsInvalidRequests(t *testing.T) {
	ctx := t.Context()
	zero := int64(0)
	if _, err := NewGetAvatarLogic(ctx, nil).GetAvatar(&pb.GetAvatarRequest{ActorId: 9, Client: "mini"}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("本人不能切换到小程序入口 %v", err)
	}
	if _, err := NewRemoveAvatarLogic(ctx, nil).RemoveAvatar(&pb.RemoveAvatarRequest{ActorId: 9, TargetId: &zero, Client: "unknown"}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("未知入口应被拒绝 %v", err)
	}
	for _, key := range []string{"", "avatars/web/0/0123456789abcdef0123456789abcdef", "avatars/mini/9/0123456789abcdef0123456789abcdef", "https://example.invalid/avatar.png"} {
		_, err := NewSetAvatarLogic(ctx, nil).SetAvatar(&pb.SetAvatarRequest{ActorId: 9, TargetId: &zero, Client: "mini", ObjectKey: key})
		if status.Code(err) != codes.InvalidArgument {
			t.Fatalf("无效或跨账号对象键未被拒绝 %v", err)
		}
	}
}
