package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// PreviewPlatformRetentionLogic 处理预览日志保留范围请求。
type PreviewPlatformRetentionLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewPreviewPlatformRetentionLogic 绑定本次预览日志保留范围的依赖。
func NewPreviewPlatformRetentionLogic(ctx context.Context, s *svc.ServiceContext) *PreviewPlatformRetentionLogic {
	return &PreviewPlatformRetentionLogic{ctx: ctx, svcCtx: s}
}

// PreviewPlatformRetention 预览日志保留范围。
func (l *PreviewPlatformRetentionLogic) PreviewPlatformRetention(in *pb.RetentionQuery) (*pb.RetentionCounts, error) {
	return jobRPC(l.ctx, l.svcCtx, in.GetActorId(), in, true, model.JobStore.Preview)
}
