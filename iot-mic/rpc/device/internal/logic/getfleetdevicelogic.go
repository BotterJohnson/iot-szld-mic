package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// GetFleetDeviceLogic 负责读取有权查看的设备档案。
type GetFleetDeviceLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewGetFleetDeviceLogic 绑定本次设备请求与服务依赖。
func NewGetFleetDeviceLogic(ctx context.Context, s *svc.ServiceContext) *GetFleetDeviceLogic {
	return &GetFleetDeviceLogic{ctx: ctx, svcCtx: s}
}

// GetFleetDevice 读取有权查看的设备档案。
func (l *GetFleetDeviceLogic) GetFleetDevice(in *pb.FleetTargetRequest) (*pb.FleetDevice, error) {
	return fleetTransaction(l.ctx, l.svcCtx, in.GetAccess(), in, model.Fleet.GetFleetDevice)
}
