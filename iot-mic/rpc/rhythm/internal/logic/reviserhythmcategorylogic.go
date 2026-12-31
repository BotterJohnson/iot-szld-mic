package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
)

// ReviseRhythmCategoryLogic 处理复制分类为新修订请求。
type ReviseRhythmCategoryLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewReviseRhythmCategoryLogic 创建当前请求专用逻辑。
func NewReviseRhythmCategoryLogic(ctx context.Context, s *svc.ServiceContext) *ReviseRhythmCategoryLogic {
	return &ReviseRhythmCategoryLogic{ctx: ctx, svcCtx: s}
}

// ReviseRhythmCategory 复制分类为新修订。
func (l *ReviseRhythmCategoryLogic) ReviseRhythmCategory(in *pb.RhythmCategoryTarget) (*pb.RhythmDraftResult, error) {
	return draftCall(l.ctx, l.svcCtx, in.GetActorId(), in, false, model.Drafts.ReviseRhythmCategory)
}
