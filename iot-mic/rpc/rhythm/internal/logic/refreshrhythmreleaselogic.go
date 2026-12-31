package logic

import (
	"context"
	"database/sql"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
)

// RefreshRhythmReleaseLogic 处理手动重建已发布目录缓存的请求。
type RefreshRhythmReleaseLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewRefreshRhythmReleaseLogic 绑定本次请求与律动服务依赖。
func NewRefreshRhythmReleaseLogic(ctx context.Context, s *svc.ServiceContext) *RefreshRhythmReleaseLogic {
	return &RefreshRhythmReleaseLogic{ctx: ctx, svcCtx: s}
}

// RefreshRhythmRelease 手动重建已发布目录缓存。
func (l *RefreshRhythmReleaseLogic) RefreshRhythmRelease(in *pb.RhythmReleaseTarget) (*pb.RhythmReleaseResult, error) {
	if err := checkReleaseTarget(in); err != nil {
		return nil, err
	}
	// 直接从数据库读取，手动刷新失败时返回真实错误。
	return releaseTx(l.ctx, l.svcCtx, true, func(tx *sql.Tx) (*pb.RhythmReleaseResult, error) {
		return model.RefreshPublished(l.ctx, tx, l.svcCtx.Cache, *in.Id)
	})
}
