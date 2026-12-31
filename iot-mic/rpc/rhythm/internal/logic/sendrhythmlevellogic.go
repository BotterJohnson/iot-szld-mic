package logic

import (
	"context"
	"database/sql"

	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/rhythm/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// SendRhythmLevelLogic 处理按当前版本和设备能力下发档位请求。
type SendRhythmLevelLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewSendRhythmLevelLogic 绑定本次按当前版本和设备能力下发档位的依赖。
func NewSendRhythmLevelLogic(ctx context.Context, s *svc.ServiceContext) *SendRhythmLevelLogic {
	return &SendRhythmLevelLogic{ctx: ctx, svcCtx: s}
}

// SendRhythmLevel 按当前版本和设备能力下发档位。
func (l *SendRhythmLevelLogic) SendRhythmLevel(in *pb.RhythmSendRequest) (*pb.RhythmCommand, error) {
	if in == nil || in.VersionId == nil || in.LevelId == nil || !rhythmRequestID.MatchString(in.RequestId) {
		return nil, status.Error(codes.InvalidArgument, "缺少版本、档位或请求号无效")
	}
	p, err := rhythmProfile(l.ctx, l.svcCtx, in.Access)
	if err != nil {
		return nil, err
	}
	// 持有发布共享锁直到设备服务返回；网络结果不明时凭原请求号查询，禁止自动重发。
	return releaseTx(l.ctx, l.svcCtx, false, func(tx *sql.Tx) (*pb.RhythmCommand, error) {
		return dispatchPublished(l.ctx, tx, l.svcCtx.Device, p, in)
	})
}
