package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// UpdatePlatformJobLogic 处理修改停用任务请求。
type UpdatePlatformJobLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewUpdatePlatformJobLogic 绑定本次修改停用任务的依赖。
func NewUpdatePlatformJobLogic(ctx context.Context, s *svc.ServiceContext) *UpdatePlatformJobLogic {
	return &UpdatePlatformJobLogic{ctx: ctx, svcCtx: s}
}

// UpdatePlatformJob 修改停用任务。
func (l *UpdatePlatformJobLogic) UpdatePlatformJob(in *pb.JobUpdate) (*pb.JobSaved, error) {
	return jobRPC(l.ctx, l.svcCtx, in.GetActorId(), in, false, model.JobStore.Update)
}
