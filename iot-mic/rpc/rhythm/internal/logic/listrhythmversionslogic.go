package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
)

// ListRhythmVersionsLogic 处理分页查看律动版本请求。
type ListRhythmVersionsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewListRhythmVersionsLogic 创建当前请求专用逻辑。
func NewListRhythmVersionsLogic(ctx context.Context, s *svc.ServiceContext) *ListRhythmVersionsLogic {
	return &ListRhythmVersionsLogic{ctx: ctx, svcCtx: s}
}

// ListRhythmVersions 分页查看律动版本。
func (l *ListRhythmVersionsLogic) ListRhythmVersions(in *pb.RhythmVersionQuery) (*pb.RhythmVersionList, error) {
	return draftCall(l.ctx, l.svcCtx, in.GetActorId(), in, true, model.Drafts.ListRhythmVersions)
}
