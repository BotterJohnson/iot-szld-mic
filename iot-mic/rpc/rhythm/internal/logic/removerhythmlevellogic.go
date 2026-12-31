package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
)

// RemoveRhythmLevelLogic 处理移除档位及分段请求。
type RemoveRhythmLevelLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewRemoveRhythmLevelLogic 创建当前请求专用逻辑。
func NewRemoveRhythmLevelLogic(ctx context.Context, s *svc.ServiceContext) *RemoveRhythmLevelLogic {
	return &RemoveRhythmLevelLogic{ctx: ctx, svcCtx: s}
}

// RemoveRhythmLevel 移除档位及分段。
func (l *RemoveRhythmLevelLogic) RemoveRhythmLevel(in *pb.RhythmLevelTarget) (*pb.RhythmDraftResult, error) {
	return draftCall(l.ctx, l.svcCtx, in.GetActorId(), in, false, model.Drafts.RemoveRhythmLevel)
}
