package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// CreateFleetGroupLogic 负责创建设备组。
type CreateFleetGroupLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewCreateFleetGroupLogic 绑定本次设备请求与服务依赖。
func NewCreateFleetGroupLogic(ctx context.Context, s *svc.ServiceContext) *CreateFleetGroupLogic {
	return &CreateFleetGroupLogic{ctx: ctx, svcCtx: s}
}

// CreateFleetGroup 创建设备组。
func (l *CreateFleetGroupLogic) CreateFleetGroup(in *pb.FleetGroupCreateRequest) (*pb.FleetResult, error) {
	return fleetTransaction(l.ctx, l.svcCtx, in.GetAccess(), in, model.Fleet.CreateFleetGroup)
}
