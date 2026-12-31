package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// ActivateFleetDeviceLogic 负责首次激活设备。
type ActivateFleetDeviceLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewActivateFleetDeviceLogic 绑定本次设备请求与服务依赖。
func NewActivateFleetDeviceLogic(ctx context.Context, s *svc.ServiceContext) *ActivateFleetDeviceLogic {
	return &ActivateFleetDeviceLogic{ctx: ctx, svcCtx: s}
}

// ActivateFleetDevice 首次激活设备。
func (l *ActivateFleetDeviceLogic) ActivateFleetDevice(in *pb.FleetActivateRequest) (*pb.FleetResult, error) {
	return fleetTransaction(l.ctx, l.svcCtx, in.GetAccess(), in, model.Fleet.ActivateFleetDevice)
}
