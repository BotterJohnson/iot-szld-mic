package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// SetFleetOverrideLogic 负责设置单机例外。
type SetFleetOverrideLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewSetFleetOverrideLogic 绑定本次设备请求与服务依赖。
func NewSetFleetOverrideLogic(ctx context.Context, s *svc.ServiceContext) *SetFleetOverrideLogic {
	return &SetFleetOverrideLogic{ctx: ctx, svcCtx: s}
}

// SetFleetOverride 设置单机例外。
func (l *SetFleetOverrideLogic) SetFleetOverride(in *pb.FleetOverrideRequest) (*pb.FleetResult, error) {
	return fleetTransaction(l.ctx, l.svcCtx, in.GetAccess(), in, model.Fleet.SetFleetOverride)
}
