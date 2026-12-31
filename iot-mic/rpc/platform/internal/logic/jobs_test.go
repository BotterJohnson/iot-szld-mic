package logic

import (
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"testing"
)

// TestPlatformJobBoundary 未授权、无数据库、未明确期限和未注册的处理器均不得被受理。
func TestPlatformJobBoundary(t *testing.T) {
	s := &svc.ServiceContext{}
	ctx := t.Context()
	if _, err := NewListPlatformJobsLogic(ctx, s).ListPlatformJobs(nil); status.Code(err) != codes.PermissionDenied {
		t.Fatal("缺少主体时不应读取任务")
	}
	if _, err := NewListPlatformJobsLogic(ctx, s).ListPlatformJobs(&pb.JobPage{ActorId: 2, Page: 1, PageSize: 20}); status.Code(err) != codes.Unavailable {
		t.Fatal("缺少数据库时不应成功")
	}
	if _, err := NewApplyPlatformRetentionLogic(ctx, s).ApplyPlatformRetention(&pb.RetentionApply{ActorId: 1, Kind: "job", Limit: 2, Days: 30}); status.Code(err) != codes.InvalidArgument {
		t.Fatal("缺少确认标记")
	}
	if _, err := NewPurgePlatformLogsLogic(ctx, s).PurgePlatformLogs(&pb.RetentionPurge{ActorId: 1, Confirmed: true, Kind: "job", Limit: 0}); status.Code(err) != codes.InvalidArgument {
		t.Fatal("清理数量必须显式指定")
	}
}
