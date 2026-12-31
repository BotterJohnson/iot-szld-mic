package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// GetFleetCapabilitiesLogic 负责查看单机能力。
type GetFleetCapabilitiesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewGetFleetCapabilitiesLogic 绑定本次设备请求与服务依赖。
func NewGetFleetCapabilitiesLogic(ctx context.Context, s *svc.ServiceContext) *GetFleetCapabilitiesLogic {
	return &GetFleetCapabilitiesLogic{ctx: ctx, svcCtx: s}
}

// GetFleetCapabilities 查看单机能力。
func (l *GetFleetCapabilitiesLogic) GetFleetCapabilities(in *pb.FleetTargetRequest) (*pb.FleetCapabilities, error) {
	return fleetTransaction(l.ctx, l.svcCtx, in.GetAccess(), in, model.Fleet.GetFleetCapabilities)
}
