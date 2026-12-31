package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
)

// SetRhythmFitLogic 处理设置模式适配条件请求。
type SetRhythmFitLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewSetRhythmFitLogic 创建当前请求专用逻辑。
func NewSetRhythmFitLogic(ctx context.Context, s *svc.ServiceContext) *SetRhythmFitLogic {
	return &SetRhythmFitLogic{ctx: ctx, svcCtx: s}
}

// SetRhythmFit 设置模式适配条件。
func (l *SetRhythmFitLogic) SetRhythmFit(in *pb.RhythmFitInput) (*pb.RhythmDraftResult, error) {
	return draftCall(l.ctx, l.svcCtx, in.GetActorId(), in, false, model.Drafts.SetRhythmFit)
}
