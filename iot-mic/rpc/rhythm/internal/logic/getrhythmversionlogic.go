package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
)

// GetRhythmVersionLogic 处理查看律动版本目录请求。
type GetRhythmVersionLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewGetRhythmVersionLogic 创建当前请求专用逻辑。
func NewGetRhythmVersionLogic(ctx context.Context, s *svc.ServiceContext) *GetRhythmVersionLogic {
	return &GetRhythmVersionLogic{ctx: ctx, svcCtx: s}
}

// GetRhythmVersion 查看律动版本目录。
func (l *GetRhythmVersionLogic) GetRhythmVersion(in *pb.RhythmVersionTarget) (*pb.RhythmVersionDetail, error) {
	return draftCall(l.ctx, l.svcCtx, in.GetActorId(), in, true, model.Drafts.GetRhythmVersion)
}
