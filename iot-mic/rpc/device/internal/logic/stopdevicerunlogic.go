package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// StopDeviceRunLogic 承接提交停止指令的请求。
type StopDeviceRunLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewStopDeviceRunLogic 为本次运维请求绑定上下文及设备服务。
func NewStopDeviceRunLogic(ctx context.Context, s *svc.ServiceContext) *StopDeviceRunLogic {
	return &StopDeviceRunLogic{ctx: ctx, svcCtx: s}
}

// StopDeviceRun 提交停止指令。
func (l *StopDeviceRunLogic) StopDeviceRun(in *pb.OpsRunRequest) (*pb.OpsCommand, error) {
	if in == nil {
		return nil, opsBad
	}

	return dispatchCommand(l.ctx, l.svcCtx, in.Access, in.DeviceId, in.RequestId, "stop", nil)
}
