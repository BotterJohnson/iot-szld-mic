package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// ScanFleetCodeLogic 负责扫码回查原档案。
type ScanFleetCodeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewScanFleetCodeLogic 绑定本次设备请求与服务依赖。
func NewScanFleetCodeLogic(ctx context.Context, s *svc.ServiceContext) *ScanFleetCodeLogic {
	return &ScanFleetCodeLogic{ctx: ctx, svcCtx: s}
}

// ScanFleetCode 扫码回查原档案。
func (l *ScanFleetCodeLogic) ScanFleetCode(in *pb.FleetScanRequest) (*pb.FleetDevice, error) {
	return fleetTransaction(l.ctx, l.svcCtx, in.GetAccess(), in, model.Fleet.ScanFleetCode)
}
