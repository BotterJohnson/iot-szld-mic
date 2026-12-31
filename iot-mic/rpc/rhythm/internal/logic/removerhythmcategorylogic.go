package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
)

// RemoveRhythmCategoryLogic 处理移出律动分类请求。
type RemoveRhythmCategoryLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewRemoveRhythmCategoryLogic 创建当前请求专用逻辑。
func NewRemoveRhythmCategoryLogic(ctx context.Context, s *svc.ServiceContext) *RemoveRhythmCategoryLogic {
	return &RemoveRhythmCategoryLogic{ctx: ctx, svcCtx: s}
}

// RemoveRhythmCategory 移出律动分类。
func (l *RemoveRhythmCategoryLogic) RemoveRhythmCategory(in *pb.RhythmCategoryTarget) (*pb.RhythmDraftResult, error) {
	return draftCall(l.ctx, l.svcCtx, in.GetActorId(), in, false, model.Drafts.RemoveRhythmCategory)
}
