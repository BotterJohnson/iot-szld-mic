package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
)

// SetRhythmDefaultLogic 处理切换已发布默认版的请求。
type SetRhythmDefaultLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewSetRhythmDefaultLogic 绑定本次请求与律动服务依赖。
func NewSetRhythmDefaultLogic(ctx context.Context, s *svc.ServiceContext) *SetRhythmDefaultLogic {
	return &SetRhythmDefaultLogic{ctx: ctx, svcCtx: s}
}

// SetRhythmDefault 切换已发布默认版。
func (l *SetRhythmDefaultLogic) SetRhythmDefault(in *pb.RhythmReleaseTarget) (*pb.RhythmReleaseResult, error) {
	return changeRelease(l.ctx, l.svcCtx, in, model.ReleaseStore.SetDefault)
}
