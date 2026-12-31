package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// RemoveFleetOverrideLogic 负责恢复当前型号默认值。
type RemoveFleetOverrideLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewRemoveFleetOverrideLogic 绑定本次设备请求与服务依赖。
func NewRemoveFleetOverrideLogic(ctx context.Context, s *svc.ServiceContext) *RemoveFleetOverrideLogic {
	return &RemoveFleetOverrideLogic{ctx: ctx, svcCtx: s}
}

// RemoveFleetOverride 恢复当前型号默认值。
func (l *RemoveFleetOverrideLogic) RemoveFleetOverride(in *pb.FleetResetRequest) (*pb.FleetResult, error) {
	return fleetTransaction(l.ctx, l.svcCtx, in.GetAccess(), in, model.Fleet.RemoveFleetOverride)
}
