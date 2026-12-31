package logic

import (
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestSettingsBoundary 服务端独立拒绝缺失的登录主体，缺少存储时仅返回稳定错误。
func TestSettingsBoundary(t *testing.T) {
	ctx := t.Context()
	sc := &svc.ServiceContext{}
	if _, err := NewListDictTypesLogic(ctx, sc).ListDictTypes(nil); status.Code(err) != codes.PermissionDenied {
		t.Fatal("匿名访问字典")
	}
	if _, err := NewCreateParameterLogic(ctx, sc).CreateParameter(&pb.NewParameter{}); status.Code(err) != codes.PermissionDenied {
		t.Fatal("缺少操作者")
	}
	if _, err := NewListConfigGroupsLogic(ctx, sc).ListConfigGroups(&pb.SettingPage{ActorId: 7, Page: 1, PageSize: 1}); status.Code(err) != codes.Unavailable {
		t.Fatal("存储不可用仍成功")
	}
}
