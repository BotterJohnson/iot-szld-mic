package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// ExportFleetDevicesLogic 负责按范围和字段导出档案。
type ExportFleetDevicesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewExportFleetDevicesLogic 绑定本次设备请求与服务依赖。
func NewExportFleetDevicesLogic(ctx context.Context, s *svc.ServiceContext) *ExportFleetDevicesLogic {
	return &ExportFleetDevicesLogic{ctx: ctx, svcCtx: s}
}

// ExportFleetDevices 按范围和字段导出档案。
func (l *ExportFleetDevicesLogic) ExportFleetDevices(in *pb.FleetSearchRequest) (*pb.FleetExportData, error) {
	return fleetTransaction(l.ctx, l.svcCtx, in.GetAccess(), in, model.Fleet.ExportFleetDevices)
}
