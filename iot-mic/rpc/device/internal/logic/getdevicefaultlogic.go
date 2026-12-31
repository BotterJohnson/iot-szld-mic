package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// GetDeviceFaultLogic 承接读取故障详情、附件编号和维修时间线的请求。
type GetDeviceFaultLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewGetDeviceFaultLogic 为本次运维请求绑定上下文及设备服务。
func NewGetDeviceFaultLogic(ctx context.Context, s *svc.ServiceContext) *GetDeviceFaultLogic {
	return &GetDeviceFaultLogic{ctx: ctx, svcCtx: s}
}

// GetDeviceFault 读取故障详情、附件编号和维修时间线。
func (l *GetDeviceFaultLogic) GetDeviceFault(in *pb.OpsFaultRequest) (*pb.OpsFaultDetail, error) {
	if in == nil {
		return nil, opsBad
	}

	// 先核对故障归属，再读取同一批附件及维修证据。
	return opsDevice(l.ctx, l.svcCtx, in.Access, in.DeviceId, true, func(o model.Operations) (*pb.OpsFaultDetail, error) {
		return o.Fault(l.ctx, in.DeviceId, in.FaultId)
	})
}
