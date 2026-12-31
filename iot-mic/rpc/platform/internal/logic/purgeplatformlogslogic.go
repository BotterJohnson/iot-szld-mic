package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// PurgePlatformLogsLogic 处理分批清理已到期日志请求。
type PurgePlatformLogsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewPurgePlatformLogsLogic 绑定本次分批清理已到期日志的依赖。
func NewPurgePlatformLogsLogic(ctx context.Context, s *svc.ServiceContext) *PurgePlatformLogsLogic {
	return &PurgePlatformLogsLogic{ctx: ctx, svcCtx: s}
}

// PurgePlatformLogs 分批清理已到期日志。
func (l *PurgePlatformLogsLogic) PurgePlatformLogs(in *pb.RetentionPurge) (*pb.RetentionBatch, error) {
	if in.GetActorId() > 0 && (!in.Confirmed || in.Limit < 1 || in.Limit > 1000) {
		return nil, status.Error(codes.InvalidArgument, "请确认有效的保留范围和批量上限")
	}
	return jobRPC(l.ctx, l.svcCtx, in.GetActorId(), in, false, model.JobStore.Purge)
}
