package logic

import (
	"context"
	"strings"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// CloseDeviceFaultLogic 承接登记最终结果并关闭故障单的请求。
type CloseDeviceFaultLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewCloseDeviceFaultLogic 为本次运维请求绑定上下文及设备服务。
func NewCloseDeviceFaultLogic(ctx context.Context, s *svc.ServiceContext) *CloseDeviceFaultLogic {
	return &CloseDeviceFaultLogic{ctx: ctx, svcCtx: s}
}

// CloseDeviceFault 登记最终结果并关闭故障单。
func (l *CloseDeviceFaultLogic) CloseDeviceFault(in *pb.OpsCloseRequest) (*pb.OpsResult, error) {
	if in == nil {
		return nil, opsBad
	}
	if !opsText(in.Resolution, 2000) {
		return nil, opsBad
	}
	// 取得故障单锁后一次写入结案记录和最终状态。
	return opsDevice(l.ctx, l.svcCtx, in.Access, in.DeviceId, false, func(o model.Operations) (*pb.OpsResult, error) {
		err := o.Repair(l.ctx, in.DeviceId, in.FaultId, in.Access.ActorId, "", strings.TrimSpace(in.Resolution))
		return &pb.OpsResult{Id: in.FaultId}, err
	})
}
