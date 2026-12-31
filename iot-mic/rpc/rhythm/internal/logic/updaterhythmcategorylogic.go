package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
)

// UpdateRhythmCategoryLogic 处理编辑分类与目录顺序请求。
type UpdateRhythmCategoryLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewUpdateRhythmCategoryLogic 创建当前请求专用逻辑。
func NewUpdateRhythmCategoryLogic(ctx context.Context, s *svc.ServiceContext) *UpdateRhythmCategoryLogic {
	return &UpdateRhythmCategoryLogic{ctx: ctx, svcCtx: s}
}

// UpdateRhythmCategory 编辑分类与目录顺序。
func (l *UpdateRhythmCategoryLogic) UpdateRhythmCategory(in *pb.RhythmCategoryUpdate) (*pb.RhythmDraftResult, error) {
	return draftCall(l.ctx, l.svcCtx, in.GetActorId(), in, false, model.Drafts.UpdateRhythmCategory)
}
