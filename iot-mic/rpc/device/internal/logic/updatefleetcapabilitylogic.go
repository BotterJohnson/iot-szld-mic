package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// UpdateFleetCapabilityLogic 负责维护能力总开关。
type UpdateFleetCapabilityLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewUpdateFleetCapabilityLogic 绑定本次设备请求与服务依赖。
func NewUpdateFleetCapabilityLogic(ctx context.Context, s *svc.ServiceContext) *UpdateFleetCapabilityLogic {
	return &UpdateFleetCapabilityLogic{ctx: ctx, svcCtx: s}
}

// UpdateFleetCapability 维护能力总开关。
func (l *UpdateFleetCapabilityLogic) UpdateFleetCapability(in *pb.FleetCapabilityUpdateRequest) (*pb.FleetResult, error) {
	return fleetTransaction(l.ctx, l.svcCtx, in.GetAccess(), in, model.Fleet.UpdateFleetCapability)
}
