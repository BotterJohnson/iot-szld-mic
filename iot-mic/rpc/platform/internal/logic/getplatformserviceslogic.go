package logic

import (
	"context"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/internal/localdev"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// GetPlatformServicesLogic 处理查询 Prometheus 采集状态请求。
type GetPlatformServicesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewGetPlatformServicesLogic 绑定本次请求和服务依赖。
func NewGetPlatformServicesLogic(ctx context.Context, s *svc.ServiceContext) *GetPlatformServicesLogic {
	return &GetPlatformServicesLogic{ctx: ctx, svcCtx: s}
}

// GetPlatformServices 查询 Prometheus 采集状态。
func (l *GetPlatformServicesLogic) GetPlatformServices(in *pb.PlatformStatusQuery) (*pb.PlatformServiceList, error) {
	if in.GetActorId() <= 0 {
		return nil, observeDenied
	}
	endpoint := "http://127.0.0.1:19090"
	if localdev.Docker() {
		endpoint = "http://prometheus:9090"
	}
	return observeServices(l.ctx, endpoint, time.Now())
}
