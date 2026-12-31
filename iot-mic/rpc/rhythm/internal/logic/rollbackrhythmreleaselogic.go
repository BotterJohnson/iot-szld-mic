package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// RollbackRhythmReleaseLogic 处理将默认版回退至历史版本的请求。
type RollbackRhythmReleaseLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewRollbackRhythmReleaseLogic 绑定本次请求与律动服务依赖。
func NewRollbackRhythmReleaseLogic(ctx context.Context, s *svc.ServiceContext) *RollbackRhythmReleaseLogic {
	return &RollbackRhythmReleaseLogic{ctx: ctx, svcCtx: s}
}

// RollbackRhythmRelease 将默认版回退至历史版本。
func (l *RollbackRhythmReleaseLogic) RollbackRhythmRelease(in *pb.RhythmRollbackTarget) (*pb.RhythmReleaseResult, error) {
	if in.GetActorId() <= 0 {
		return nil, status.Error(codes.PermissionDenied, "缺少律动操作者")
	}
	if in.DisableId != nil && in.Id != nil && *in.Id == *in.DisableId {
		return nil, status.Error(codes.InvalidArgument, "不能停用回退目标")
	}
	target := &pb.RhythmReleaseTarget{ActorId: in.ActorId, Id: in.Id}
	// 传入单独校验过的待停用主键，与恢复默认版共用事务。
	return changeRelease(l.ctx, l.svcCtx, target, func(store model.ReleaseStore, ctx context.Context, id int64) (*pb.RhythmReleaseResult, error) {
		return store.Rollback(ctx, id, in.DisableId)
	})
}
