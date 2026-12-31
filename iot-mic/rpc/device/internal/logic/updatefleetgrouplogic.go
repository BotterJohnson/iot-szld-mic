package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// UpdateFleetGroupLogic 负责修改设备组或移动父级。
type UpdateFleetGroupLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewUpdateFleetGroupLogic 绑定本次设备请求与服务依赖。
func NewUpdateFleetGroupLogic(ctx context.Context, s *svc.ServiceContext) *UpdateFleetGroupLogic {
	return &UpdateFleetGroupLogic{ctx: ctx, svcCtx: s}
}

// UpdateFleetGroup 修改设备组或移动父级。
func (l *UpdateFleetGroupLogic) UpdateFleetGroup(in *pb.FleetGroupUpdateRequest) (*pb.FleetResult, error) {
	return fleetTransaction(l.ctx, l.svcCtx, in.GetAccess(), in, model.Fleet.UpdateFleetGroup)
}
