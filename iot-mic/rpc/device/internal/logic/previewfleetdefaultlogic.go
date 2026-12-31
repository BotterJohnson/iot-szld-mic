package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// PreviewFleetDefaultLogic 负责预览型号能力变更影响。
type PreviewFleetDefaultLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewPreviewFleetDefaultLogic 绑定本次设备请求与服务依赖。
func NewPreviewFleetDefaultLogic(ctx context.Context, s *svc.ServiceContext) *PreviewFleetDefaultLogic {
	return &PreviewFleetDefaultLogic{ctx: ctx, svcCtx: s}
}

// PreviewFleetDefault 预览型号能力变更影响。
func (l *PreviewFleetDefaultLogic) PreviewFleetDefault(in *pb.FleetDefaultRequest) (*pb.FleetImpact, error) {
	return fleetTransaction(l.ctx, l.svcCtx, in.GetAccess(), in, model.Fleet.PreviewFleetDefault)
}
