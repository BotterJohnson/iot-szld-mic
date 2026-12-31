package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
)

// DisableRhythmReleaseLogic 处理停用已发布版本的请求。
type DisableRhythmReleaseLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewDisableRhythmReleaseLogic 绑定本次请求与律动服务依赖。
func NewDisableRhythmReleaseLogic(ctx context.Context, s *svc.ServiceContext) *DisableRhythmReleaseLogic {
	return &DisableRhythmReleaseLogic{ctx: ctx, svcCtx: s}
}

// DisableRhythmRelease 停用已发布版本。
func (l *DisableRhythmReleaseLogic) DisableRhythmRelease(in *pb.RhythmReleaseTarget) (*pb.RhythmReleaseResult, error) {
	return changeRelease(l.ctx, l.svcCtx, in, model.ReleaseStore.Disable)
}
