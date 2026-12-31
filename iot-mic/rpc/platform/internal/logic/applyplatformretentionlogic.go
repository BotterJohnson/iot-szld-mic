package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ApplyPlatformRetentionLogic 处理为一批未设期限记录设置保留天数请求。
type ApplyPlatformRetentionLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewApplyPlatformRetentionLogic 绑定本次为一批未设期限记录设置保留天数的依赖。
func NewApplyPlatformRetentionLogic(ctx context.Context, s *svc.ServiceContext) *ApplyPlatformRetentionLogic {
	return &ApplyPlatformRetentionLogic{ctx: ctx, svcCtx: s}
}

// ApplyPlatformRetention 为一批未设期限记录设置保留天数。
func (l *ApplyPlatformRetentionLogic) ApplyPlatformRetention(in *pb.RetentionApply) (*pb.RetentionBatch, error) {
	if in.GetActorId() > 0 && (!in.Confirmed || in.Limit < 1 || in.Limit > 1000 || in.Days < 1 || in.Days > 36500) {
		return nil, status.Error(codes.InvalidArgument, "请确认有效的保留范围和批量上限")
	}
	return jobRPC(l.ctx, l.svcCtx, in.GetActorId(), in, false, model.JobStore.Apply)
}
