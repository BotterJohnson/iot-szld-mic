package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// TriggerPlatformJobLogic 处理手动触发任务请求。
type TriggerPlatformJobLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewTriggerPlatformJobLogic 绑定本次手动触发任务的依赖。
func NewTriggerPlatformJobLogic(ctx context.Context, s *svc.ServiceContext) *TriggerPlatformJobLogic {
	return &TriggerPlatformJobLogic{ctx: ctx, svcCtx: s}
}

// TriggerPlatformJob 手动触发任务。
func (l *TriggerPlatformJobLogic) TriggerPlatformJob(in *pb.JobTrigger) (*pb.JobTriggered, error) {
	return jobRPC(l.ctx, l.svcCtx, in.GetActorId(), in, false, model.JobStore.Trigger)
}
