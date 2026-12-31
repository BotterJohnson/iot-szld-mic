package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// SetPlatformJobEnabledLogic 处理设置自动调度状态请求。
type SetPlatformJobEnabledLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewSetPlatformJobEnabledLogic 绑定本次设置自动调度状态的依赖。
func NewSetPlatformJobEnabledLogic(ctx context.Context, s *svc.ServiceContext) *SetPlatformJobEnabledLogic {
	return &SetPlatformJobEnabledLogic{ctx: ctx, svcCtx: s}
}

// SetPlatformJobEnabled 设置自动调度状态。
func (l *SetPlatformJobEnabledLogic) SetPlatformJobEnabled(in *pb.JobSwitch) (*pb.JobSaved, error) {
	return jobRPC(l.ctx, l.svcCtx, in.GetActorId(), in, false, model.JobStore.Switch)
}
