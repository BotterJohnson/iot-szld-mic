package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// SearchFleetDevicesLogic 负责组合筛选有权查看的设备。
type SearchFleetDevicesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewSearchFleetDevicesLogic 绑定本次设备请求与服务依赖。
func NewSearchFleetDevicesLogic(ctx context.Context, s *svc.ServiceContext) *SearchFleetDevicesLogic {
	return &SearchFleetDevicesLogic{ctx: ctx, svcCtx: s}
}

// SearchFleetDevices 组合筛选有权查看的设备。
func (l *SearchFleetDevicesLogic) SearchFleetDevices(in *pb.FleetSearchRequest) (*pb.FleetPage, error) {
	return fleetTransaction(l.ctx, l.svcCtx, in.GetAccess(), in, model.Fleet.SearchFleetDevices)
}
