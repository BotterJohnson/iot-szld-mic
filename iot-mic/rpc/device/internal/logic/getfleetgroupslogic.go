package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// GetFleetGroupsLogic 负责查看设备的直接所属组。
type GetFleetGroupsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewGetFleetGroupsLogic 绑定本次设备请求与服务依赖。
func NewGetFleetGroupsLogic(ctx context.Context, s *svc.ServiceContext) *GetFleetGroupsLogic {
	return &GetFleetGroupsLogic{ctx: ctx, svcCtx: s}
}

// GetFleetGroups 查看设备的直接所属组。
func (l *GetFleetGroupsLogic) GetFleetGroups(in *pb.FleetTargetRequest) (*pb.FleetGroups, error) {
	return fleetTransaction(l.ctx, l.svcCtx, in.GetAccess(), in, model.Fleet.GetFleetGroups)
}
