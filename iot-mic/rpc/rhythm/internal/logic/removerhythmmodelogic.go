package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
)

// RemoveRhythmModeLogic 处理移除律动模式请求。
type RemoveRhythmModeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewRemoveRhythmModeLogic 创建当前请求专用逻辑。
func NewRemoveRhythmModeLogic(ctx context.Context, s *svc.ServiceContext) *RemoveRhythmModeLogic {
	return &RemoveRhythmModeLogic{ctx: ctx, svcCtx: s}
}

// RemoveRhythmMode 移除律动模式。
func (l *RemoveRhythmModeLogic) RemoveRhythmMode(in *pb.RhythmModeTarget) (*pb.RhythmDraftResult, error) {
	return draftCall(l.ctx, l.svcCtx, in.GetActorId(), in, false, model.Drafts.RemoveRhythmMode)
}
