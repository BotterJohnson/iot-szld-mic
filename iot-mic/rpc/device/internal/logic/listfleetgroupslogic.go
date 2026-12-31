package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// ListFleetGroupsLogic 负责读取设备分组树。
type ListFleetGroupsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewListFleetGroupsLogic 绑定本次设备请求与服务依赖。
func NewListFleetGroupsLogic(ctx context.Context, s *svc.ServiceContext) *ListFleetGroupsLogic {
	return &ListFleetGroupsLogic{ctx: ctx, svcCtx: s}
}

// ListFleetGroups 读取设备分组树。
func (l *ListFleetGroupsLogic) ListFleetGroups(in *pb.FleetDirectoryRequest) (*pb.FleetGroups, error) {
	return fleetTransaction(l.ctx, l.svcCtx, in.GetAccess(), in, model.Fleet.ListFleetGroups)
}
