package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// UpdateFleetDeviceLogic 负责修改设备档案。
type UpdateFleetDeviceLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewUpdateFleetDeviceLogic 绑定本次设备请求与服务依赖。
func NewUpdateFleetDeviceLogic(ctx context.Context, s *svc.ServiceContext) *UpdateFleetDeviceLogic {
	return &UpdateFleetDeviceLogic{ctx: ctx, svcCtx: s}
}

// UpdateFleetDevice 修改设备档案。
func (l *UpdateFleetDeviceLogic) UpdateFleetDevice(in *pb.FleetUpdateRequest) (*pb.FleetResult, error) {
	return fleetTransaction(l.ctx, l.svcCtx, in.GetAccess(), in, model.Fleet.UpdateFleetDevice)
}
