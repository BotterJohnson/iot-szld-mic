package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
)

// SaveRhythmModeLogic 处理保存律动模式请求。
type SaveRhythmModeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewSaveRhythmModeLogic 创建当前请求专用逻辑。
func NewSaveRhythmModeLogic(ctx context.Context, s *svc.ServiceContext) *SaveRhythmModeLogic {
	return &SaveRhythmModeLogic{ctx: ctx, svcCtx: s}
}

// SaveRhythmMode 保存律动模式。
func (l *SaveRhythmModeLogic) SaveRhythmMode(in *pb.RhythmModeInput) (*pb.RhythmDraftResult, error) {
	return draftCall(l.ctx, l.svcCtx, in.GetActorId(), in, false, model.Drafts.SaveRhythmMode)
}
