package logic

import (
	"context"
	"database/sql"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// SelectRhythmReleaseLogic 处理按客户端版本预览已发布目录的请求。
type SelectRhythmReleaseLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewSelectRhythmReleaseLogic 绑定本次请求与律动服务依赖。
func NewSelectRhythmReleaseLogic(ctx context.Context, s *svc.ServiceContext) *SelectRhythmReleaseLogic {
	return &SelectRhythmReleaseLogic{ctx: ctx, svcCtx: s}
}

// SelectRhythmRelease 按客户端版本预览已发布目录。
func (l *SelectRhythmReleaseLogic) SelectRhythmRelease(in *pb.RhythmSelectionQuery) (*pb.RhythmVersionDetail, error) {
	if in.GetActorId() <= 0 {
		return nil, status.Error(codes.PermissionDenied, "缺少律动操作者")
	}
	// 管理端预览使用同一快照的可选版本和冻结目录。
	return releaseTx(l.ctx, l.svcCtx, true, func(tx *sql.Tx) (*pb.RhythmVersionDetail, error) {
		return model.SelectPublished(l.ctx, tx, l.svcCtx.Cache, in.DataVersion)
	})
}
