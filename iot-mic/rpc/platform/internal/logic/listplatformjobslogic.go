package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// ListPlatformJobsLogic 处理分页查看任务和可选处理器请求。
type ListPlatformJobsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewListPlatformJobsLogic 绑定本次分页查看任务和可选处理器的依赖。
func NewListPlatformJobsLogic(ctx context.Context, s *svc.ServiceContext) *ListPlatformJobsLogic {
	return &ListPlatformJobsLogic{ctx: ctx, svcCtx: s}
}

// ListPlatformJobs 分页查看任务和可选处理器。
func (l *ListPlatformJobsLogic) ListPlatformJobs(in *pb.JobPage) (*pb.JobList, error) {
	return jobRPC(l.ctx, l.svcCtx, in.GetActorId(), in, true, model.JobStore.List)
}
