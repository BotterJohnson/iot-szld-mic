package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// GetFleetHistoryLogic 负责查询设备生命周期记录。
type GetFleetHistoryLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewGetFleetHistoryLogic 绑定本次设备请求与服务依赖。
func NewGetFleetHistoryLogic(ctx context.Context, s *svc.ServiceContext) *GetFleetHistoryLogic {
	return &GetFleetHistoryLogic{ctx: ctx, svcCtx: s}
}

// GetFleetHistory 查询设备生命周期记录。
func (l *GetFleetHistoryLogic) GetFleetHistory(in *pb.FleetHistoryRequest) (*pb.FleetEvents, error) {
	return fleetTransaction(l.ctx, l.svcCtx, in.GetAccess(), in, model.Fleet.GetFleetHistory)
}
