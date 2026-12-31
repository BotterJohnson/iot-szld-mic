package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// SetFleetGroupsLogic 负责修改设备分组关系。
type SetFleetGroupsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewSetFleetGroupsLogic 绑定本次设备请求与服务依赖。
func NewSetFleetGroupsLogic(ctx context.Context, s *svc.ServiceContext) *SetFleetGroupsLogic {
	return &SetFleetGroupsLogic{ctx: ctx, svcCtx: s}
}

// SetFleetGroups 修改设备分组关系。
func (l *SetFleetGroupsLogic) SetFleetGroups(in *pb.FleetMembersRequest) (*pb.FleetResult, error) {
	return fleetTransaction(l.ctx, l.svcCtx, in.GetAccess(), in, model.Fleet.SetFleetGroups)
}
