package logic

import (
	"testing"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestPlatformAuditBoundary 禁止无可信主体和非法筛选的内部请求。
func TestPlatformAuditBoundary(t *testing.T) {
	s := &svc.ServiceContext{}
	logins := NewListPlatformLoginsLogic(t.Context(), s)
	if _, err := logins.ListPlatformLogins(nil); status.Code(err) != codes.PermissionDenied {
		t.Fatal("匿名审计查询")
	}
	if _, err := logins.ListPlatformLogins(&pb.PlatformLoginQuery{ActorId: 1, Page: 1, PageSize: 101}); status.Code(err) != codes.InvalidArgument {
		t.Fatal("过大页")
	}
	if _, err := NewListPlatformOperationsLogic(t.Context(), s).ListPlatformOperations(&pb.PlatformOperationQuery{ActorId: 1, Page: 1, PageSize: 10, Action: "password=x"}); status.Code(err) != codes.InvalidArgument {
		t.Fatal("异常动作")
	}
	if _, err := NewGetPlatformServicesLogic(t.Context(), s).GetPlatformServices(nil); status.Code(err) != codes.PermissionDenied {
		t.Fatal("匿名监控")
	}
}
