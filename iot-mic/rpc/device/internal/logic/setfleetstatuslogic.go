package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// SetFleetStatusLogic 负责禁用或恢复设备。
type SetFleetStatusLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewSetFleetStatusLogic 绑定本次设备请求与服务依赖。
func NewSetFleetStatusLogic(ctx context.Context, s *svc.ServiceContext) *SetFleetStatusLogic {
	return &SetFleetStatusLogic{ctx: ctx, svcCtx: s}
}

// SetFleetStatus 禁用或恢复设备。
func (l *SetFleetStatusLogic) SetFleetStatus(in *pb.FleetStatusRequest) (*pb.FleetResult, error) {
	return fleetTransaction(l.ctx, l.svcCtx, in.GetAccess(), in, model.Fleet.SetFleetStatus)
}
