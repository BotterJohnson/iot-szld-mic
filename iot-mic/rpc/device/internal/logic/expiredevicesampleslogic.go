package logic

import (
	"context"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"github.com/zeromicro/go-zero/core/logx"
)

// cleanupBatch 限制单事务回收行数，定时任务与内部补偿入口共用。
const cleanupBatch = 10000

// ExpireDeviceSamplesLogic 承接内部定时任务按到期时间分批清理采样的请求。
type ExpireDeviceSamplesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewExpireDeviceSamplesLogic 为本次运维请求绑定上下文及设备服务。
func NewExpireDeviceSamplesLogic(ctx context.Context, s *svc.ServiceContext) *ExpireDeviceSamplesLogic {
	return &ExpireDeviceSamplesLogic{ctx: ctx, svcCtx: s}
}

// ExpireDeviceSamples 内部定时任务按到期时间分批清理采样。
func (l *ExpireDeviceSamplesLogic) ExpireDeviceSamples(in *pb.OpsCleanupRequest) (*pb.OpsCleanupReply, error) {
	if !svc.TrustedGateway(l.ctx) {
		return nil, opsDenied
	}
	if in == nil {
		return nil, opsBad
	}
	if in.Limit < 1 || in.Limit > cleanupBatch {
		return nil, opsBad
	}
	return expireSamples(l.ctx, l.svcCtx, in.Limit)
}

// expireSamples 每次只删除已到期的一批数据，失败时整批回滚。
func expireSamples(ctx context.Context, s *svc.ServiceContext, limit int32) (*pb.OpsCleanupReply, error) {
	// 复用业务事务超时、错误分类和提交逻辑。
	return opsTx(ctx, s, false, func(o model.Operations) (*pb.OpsCleanupReply, error) {
		deleted, err := o.ExpireSamples(ctx, limit)
		return &pb.OpsCleanupReply{Deleted: deleted}, err
	})
}

// RunSampleCleanup 由设备服务在启动时挂载，随服务关闭取消后续回收。
func RunSampleCleanup(ctx context.Context, s *svc.ServiceContext) {
	// SQL 端跳过其他副本已锁定的过期样本。
	sampleCleanupLoop(ctx, func(batch context.Context, limit int32) error {
		_, err := expireSamples(batch, s, limit)
		return err
	})
}

// sampleCleanupLoop 每分钟触发一次，单次最多五秒，不并发补跑积压任务。
func sampleCleanupLoop(ctx context.Context, run func(context.Context, int32) error) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if ctx.Err() != nil {
				return
			}
			batch, cancel := context.WithTimeout(ctx, 5*time.Second)
			err := run(batch, cleanupBatch)
			cancel()
			if err != nil && ctx.Err() == nil {
				logx.WithContext(ctx).Error("心跳采样清理失败，将于下一周期继续")
			}
		}
	}
}
