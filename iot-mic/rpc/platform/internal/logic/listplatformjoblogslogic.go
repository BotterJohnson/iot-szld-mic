package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// ListPlatformJobLogsLogic 处理查看执行尝试与重试结果请求。
type ListPlatformJobLogsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewListPlatformJobLogsLogic 绑定本次查看执行尝试与重试结果的依赖。
func NewListPlatformJobLogsLogic(ctx context.Context, s *svc.ServiceContext) *ListPlatformJobLogsLogic {
	return &ListPlatformJobLogsLogic{ctx: ctx, svcCtx: s}
}

// ListPlatformJobLogs 查看执行尝试与重试结果。
func (l *ListPlatformJobLogsLogic) ListPlatformJobLogs(in *pb.JobLogPage) (*pb.JobLogList, error) {
	return jobRPC(l.ctx, l.svcCtx, in.GetActorId(), in, true, model.JobStore.Logs)
}
