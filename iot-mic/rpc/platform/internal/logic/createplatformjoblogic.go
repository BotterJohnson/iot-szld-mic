package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// CreatePlatformJobLogic 处理新增停用任务请求。
type CreatePlatformJobLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewCreatePlatformJobLogic 绑定本次新增停用任务的依赖。
func NewCreatePlatformJobLogic(ctx context.Context, s *svc.ServiceContext) *CreatePlatformJobLogic {
	return &CreatePlatformJobLogic{ctx: ctx, svcCtx: s}
}

// CreatePlatformJob 新增停用任务。
func (l *CreatePlatformJobLogic) CreatePlatformJob(in *pb.JobCreate) (*pb.JobSaved, error) {
	return jobRPC(l.ctx, l.svcCtx, in.GetActorId(), in, false, model.JobStore.Create)
}
