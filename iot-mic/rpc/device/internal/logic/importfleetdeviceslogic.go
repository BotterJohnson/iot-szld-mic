package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// ImportFleetDevicesLogic 负责逐行导入设备并生成建档事件。
type ImportFleetDevicesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewImportFleetDevicesLogic 绑定本次设备请求与服务依赖。
func NewImportFleetDevicesLogic(ctx context.Context, s *svc.ServiceContext) *ImportFleetDevicesLogic {
	return &ImportFleetDevicesLogic{ctx: ctx, svcCtx: s}
}

// ImportFleetDevices 逐行导入设备并生成建档事件。
func (l *ImportFleetDevicesLogic) ImportFleetDevices(in *pb.FleetImportRequest) (*pb.FleetImportData, error) {
	return fleetTransaction(l.ctx, l.svcCtx, in.GetAccess(), in, model.Fleet.ImportFleetDevices)
}
