package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// PreviewFleetModelLogic 负责预览改型号后的能力。
type PreviewFleetModelLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewPreviewFleetModelLogic 绑定本次设备请求与服务依赖。
func NewPreviewFleetModelLogic(ctx context.Context, s *svc.ServiceContext) *PreviewFleetModelLogic {
	return &PreviewFleetModelLogic{ctx: ctx, svcCtx: s}
}

// PreviewFleetModel 预览改型号后的能力。
func (l *PreviewFleetModelLogic) PreviewFleetModel(in *pb.FleetPreviewRequest) (*pb.FleetPreview, error) {
	return fleetTransaction(l.ctx, l.svcCtx, in.GetAccess(), in, model.Fleet.PreviewFleetModel)
}
