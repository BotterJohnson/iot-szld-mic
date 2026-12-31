package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
)

// SaveRhythmLevelLogic 处理保存档位及分段请求。
type SaveRhythmLevelLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewSaveRhythmLevelLogic 创建当前请求专用逻辑。
func NewSaveRhythmLevelLogic(ctx context.Context, s *svc.ServiceContext) *SaveRhythmLevelLogic {
	return &SaveRhythmLevelLogic{ctx: ctx, svcCtx: s}
}

// SaveRhythmLevel 保存档位及分段。
func (l *SaveRhythmLevelLogic) SaveRhythmLevel(in *pb.RhythmLevelInput) (*pb.RhythmDraftResult, error) {
	return draftCall(l.ctx, l.svcCtx, in.GetActorId(), in, false, model.Drafts.SaveRhythmLevel)
}
