package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// GetFleetCodeLogic 负责生成设备二维码。
type GetFleetCodeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewGetFleetCodeLogic 绑定本次设备请求与服务依赖。
func NewGetFleetCodeLogic(ctx context.Context, s *svc.ServiceContext) *GetFleetCodeLogic {
	return &GetFleetCodeLogic{ctx: ctx, svcCtx: s}
}

// GetFleetCode 生成设备二维码。
func (l *GetFleetCodeLogic) GetFleetCode(in *pb.FleetCodeRequest) (*pb.FleetCode, error) {
	return fleetTransaction(l.ctx, l.svcCtx, in.GetAccess(), in, model.Fleet.GetFleetCode)
}
