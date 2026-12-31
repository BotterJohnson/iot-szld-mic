package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// ListFleetCapabilitiesLogic 负责查询全局能力字典。
type ListFleetCapabilitiesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewListFleetCapabilitiesLogic 绑定本次设备请求与服务依赖。
func NewListFleetCapabilitiesLogic(ctx context.Context, s *svc.ServiceContext) *ListFleetCapabilitiesLogic {
	return &ListFleetCapabilitiesLogic{ctx: ctx, svcCtx: s}
}

// ListFleetCapabilities 查询全局能力字典。
func (l *ListFleetCapabilitiesLogic) ListFleetCapabilities(in *pb.FleetDirectoryRequest) (*pb.FleetCapabilities, error) {
	return fleetTransaction(l.ctx, l.svcCtx, in.GetAccess(), in, model.Fleet.ListFleetCapabilities)
}
