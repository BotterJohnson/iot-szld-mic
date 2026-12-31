package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
)

// PreviewRhythmLevelLogic 处理预检档位分段请求。
type PreviewRhythmLevelLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewPreviewRhythmLevelLogic 创建当前请求专用逻辑。
func NewPreviewRhythmLevelLogic(ctx context.Context, s *svc.ServiceContext) *PreviewRhythmLevelLogic {
	return &PreviewRhythmLevelLogic{ctx: ctx, svcCtx: s}
}

// PreviewRhythmLevel 预检档位分段。
func (l *PreviewRhythmLevelLogic) PreviewRhythmLevel(in *pb.RhythmLevelPreview) (*pb.RhythmLevelCheck, error) {
	if err := draftActor(in, in.GetActorId()); err != nil {
		return nil, err
	}
	return model.CheckRhythmLevel(in.StaticRate, in.Segments), nil
}
