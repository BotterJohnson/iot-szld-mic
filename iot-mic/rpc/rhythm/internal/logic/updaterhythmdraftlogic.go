package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
)

// UpdateRhythmDraftLogic 处理编辑律动草稿请求。
type UpdateRhythmDraftLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewUpdateRhythmDraftLogic 创建当前请求专用逻辑。
func NewUpdateRhythmDraftLogic(ctx context.Context, s *svc.ServiceContext) *UpdateRhythmDraftLogic {
	return &UpdateRhythmDraftLogic{ctx: ctx, svcCtx: s}
}

// UpdateRhythmDraft 编辑律动草稿。
func (l *UpdateRhythmDraftLogic) UpdateRhythmDraft(in *pb.RhythmDraftUpdate) (*pb.RhythmDraftResult, error) {
	return draftCall(l.ctx, l.svcCtx, in.GetActorId(), in, false, model.Drafts.UpdateRhythmDraft)
}
