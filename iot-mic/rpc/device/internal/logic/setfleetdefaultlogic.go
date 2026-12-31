package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// SetFleetDefaultLogic 负责确认型号能力默认设置。
type SetFleetDefaultLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewSetFleetDefaultLogic 绑定本次设备请求与服务依赖。
func NewSetFleetDefaultLogic(ctx context.Context, s *svc.ServiceContext) *SetFleetDefaultLogic {
	return &SetFleetDefaultLogic{ctx: ctx, svcCtx: s}
}

// SetFleetDefault 确认型号能力默认设置。
func (l *SetFleetDefaultLogic) SetFleetDefault(in *pb.FleetConfirmDefaultRequest) (*pb.FleetResult, error) {
	return fleetTransaction(l.ctx, l.svcCtx, in.GetAccess(), in, model.Fleet.SetFleetDefault)
}
