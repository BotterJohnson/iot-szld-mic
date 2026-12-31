package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// GetFleetDefaultsLogic 负责查询型号能力默认配置。
type GetFleetDefaultsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewGetFleetDefaultsLogic 绑定本次设备请求与服务依赖。
func NewGetFleetDefaultsLogic(ctx context.Context, s *svc.ServiceContext) *GetFleetDefaultsLogic {
	return &GetFleetDefaultsLogic{ctx: ctx, svcCtx: s}
}

// GetFleetDefaults 查询型号能力默认配置。
func (l *GetFleetDefaultsLogic) GetFleetDefaults(in *pb.FleetTargetRequest) (*pb.FleetCapabilities, error) {
	return fleetTransaction(l.ctx, l.svcCtx, in.GetAccess(), in, model.Fleet.GetFleetDefaults)
}
