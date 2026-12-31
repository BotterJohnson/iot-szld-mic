package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// CreateFleetCapabilityLogic 负责新增能力。
type CreateFleetCapabilityLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewCreateFleetCapabilityLogic 绑定本次设备请求与服务依赖。
func NewCreateFleetCapabilityLogic(ctx context.Context, s *svc.ServiceContext) *CreateFleetCapabilityLogic {
	return &CreateFleetCapabilityLogic{ctx: ctx, svcCtx: s}
}

// CreateFleetCapability 新增能力。
func (l *CreateFleetCapabilityLogic) CreateFleetCapability(in *pb.FleetCapabilityCreateRequest) (*pb.FleetResult, error) {
	return fleetTransaction(l.ctx, l.svcCtx, in.GetAccess(), in, model.Fleet.CreateFleetCapability)
}
