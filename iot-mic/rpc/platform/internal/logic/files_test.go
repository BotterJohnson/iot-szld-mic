package logic

import (
	"encoding/base64"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"strings"
	"testing"
)

// TestPrivateFileTicket 用指定时间核对过期边界、绑定和签名配置，不依赖真实存储。
func TestPrivateFileTicket(t *testing.T) {
	t.Setenv("IOT_PLATFORM_FILE_LINK_KEY", "")
	link, err := filesIssue(7, -3, 1000)
	if err != nil || link.ExpiresAt != 1300 || len(link.Ticket) != 54 {
		t.Fatal("链接签发失败")
	}
	for _, c := range []struct {
		actor, id, now int64
		ticket         string
		ok             bool
	}{
		{7, -3, 1000, link.Ticket, true}, {7, -3, 1299, link.Ticket, true}, {7, -3, 1300, link.Ticket, false}, {7, -3, 999, link.Ticket, false},
		{8, -3, 1000, link.Ticket, false}, {7, 0, 1000, link.Ticket, false}, {7, -3, 1000, link.Ticket + "A", false}, {7, -3, 1000, strings.Repeat("A", 54), false},
	} {
		if (filesCheck(c.actor, c.id, c.ticket, c.now) == nil) != c.ok {
			t.Fatal("链接绑定或时限错误")
		}
	}
	t.Setenv("IOT_PLATFORM_FILE_LINK_KEY", "bad")
	if _, err := filesIssue(7, -3, 1000); status.Code(err) != codes.Unavailable {
		t.Fatal("配置无效时不得降级签发")
	}
	t.Setenv("IOT_PLATFORM_FILE_LINK_KEY", base64.StdEncoding.EncodeToString([]byte(strings.Repeat("x", 32))))
	if filesCheck(7, -3, link.Ticket, 1001) == nil {
		t.Fatal("密钥改变后旧签名仍被接受")
	}
}

// TestPrivateFileBoundary 缺主键、非法分类、无主体和缺少存储配置时不可读写私有文件。
func TestPrivateFileBoundary(t *testing.T) {
	s := &svc.ServiceContext{}
	ctx := t.Context()
	var zero int64
	if _, err := NewGetPrivateFileLogic(ctx, s).GetPrivateFile(&pb.PrivateFileTarget{ActorId: 1}); status.Code(err) != codes.InvalidArgument {
		t.Fatal("主键缺失")
	}
	if _, err := NewGetPrivateFileLogic(ctx, s).GetPrivateFile(&pb.PrivateFileTarget{ActorId: 1, Id: &zero}); status.Code(err) != codes.Unavailable {
		t.Fatal("历史零主键被拒或无存储放行")
	}
	if _, err := NewUploadPrivateFileLogic(ctx, s).UploadPrivateFile(nil); status.Code(err) != codes.PermissionDenied {
		t.Fatal("匿名主体可上传")
	}
	ok, order := true, int32(1)
	if _, err := NewCreateFileCategoryLogic(ctx, s).CreateFileCategory(&pb.NewFileCategory{ActorId: 1, Name: "文档", Code: "../danger", Enabled: &ok, SortOrder: &order}); status.Code(err) != codes.InvalidArgument {
		t.Fatal("非法编码仍可提交")
	}
}
