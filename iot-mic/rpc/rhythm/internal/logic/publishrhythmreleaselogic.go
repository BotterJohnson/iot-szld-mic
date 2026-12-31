package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
)

// PublishRhythmReleaseLogic 处理发布草稿或重新启用版本的请求。
type PublishRhythmReleaseLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewPublishRhythmReleaseLogic 绑定本次请求与律动服务依赖。
func NewPublishRhythmReleaseLogic(ctx context.Context, s *svc.ServiceContext) *PublishRhythmReleaseLogic {
	return &PublishRhythmReleaseLogic{ctx: ctx, svcCtx: s}
}

// PublishRhythmRelease 发布草稿或重新启用版本。
func (l *PublishRhythmReleaseLogic) PublishRhythmRelease(in *pb.RhythmReleaseTarget) (*pb.RhythmReleaseResult, error) {
	return changeRelease(l.ctx, l.svcCtx, in, model.ReleaseStore.Publish)
}
