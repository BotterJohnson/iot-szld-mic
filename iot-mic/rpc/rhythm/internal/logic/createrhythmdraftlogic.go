package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
)

// CreateRhythmDraftLogic 处理新建律动草稿请求。
type CreateRhythmDraftLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewCreateRhythmDraftLogic 创建当前请求专用逻辑。
func NewCreateRhythmDraftLogic(ctx context.Context, s *svc.ServiceContext) *CreateRhythmDraftLogic {
	return &CreateRhythmDraftLogic{ctx: ctx, svcCtx: s}
}

// CreateRhythmDraft 新建律动草稿。
func (l *CreateRhythmDraftLogic) CreateRhythmDraft(in *pb.RhythmDraftCreate) (*pb.RhythmDraftResult, error) {
	return draftCall(l.ctx, l.svcCtx, in.GetActorId(), in, false, model.Drafts.CreateRhythmDraft)
}
