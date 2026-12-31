package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
)

// CreateRhythmCategoryLogic 处理新增律动分类请求。
type CreateRhythmCategoryLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewCreateRhythmCategoryLogic 创建当前请求专用逻辑。
func NewCreateRhythmCategoryLogic(ctx context.Context, s *svc.ServiceContext) *CreateRhythmCategoryLogic {
	return &CreateRhythmCategoryLogic{ctx: ctx, svcCtx: s}
}

// CreateRhythmCategory 新增律动分类。
func (l *CreateRhythmCategoryLogic) CreateRhythmCategory(in *pb.RhythmCategoryCreate) (*pb.RhythmDraftResult, error) {
	return draftCall(l.ctx, l.svcCtx, in.GetActorId(), in, false, model.Drafts.CreateRhythmCategory)
}
