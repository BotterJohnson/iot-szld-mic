package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// CreateFleetDeviceLogic 负责新建设备档案。
type CreateFleetDeviceLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewCreateFleetDeviceLogic 绑定本次设备请求与服务依赖。
func NewCreateFleetDeviceLogic(ctx context.Context, s *svc.ServiceContext) *CreateFleetDeviceLogic {
	return &CreateFleetDeviceLogic{ctx: ctx, svcCtx: s}
}

// CreateFleetDevice 新建设备档案。
func (l *CreateFleetDeviceLogic) CreateFleetDevice(in *pb.FleetCreateRequest) (*pb.FleetResult, error) {
	return fleetTransaction(l.ctx, l.svcCtx, in.GetAccess(), in, model.Fleet.CreateFleetDevice)
}
