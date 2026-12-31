package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
)

// PreviewRhythmFitLogic 处理模拟型号与能力适配请求。
type PreviewRhythmFitLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewPreviewRhythmFitLogic 创建当前请求专用逻辑。
func NewPreviewRhythmFitLogic(ctx context.Context, s *svc.ServiceContext) *PreviewRhythmFitLogic {
	return &PreviewRhythmFitLogic{ctx: ctx, svcCtx: s}
}

// PreviewRhythmFit 模拟型号与能力适配。
func (l *PreviewRhythmFitLogic) PreviewRhythmFit(in *pb.RhythmFitPreview) (*pb.RhythmFitResult, error) {
	return draftCall(l.ctx, l.svcCtx, in.GetActorId(), in, true, model.Drafts.PreviewRhythmFit)
}
