package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// StartDeviceRunLogic 承接提交启动指令的请求。
type StartDeviceRunLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewStartDeviceRunLogic 为本次运维请求绑定上下文及设备服务。
func NewStartDeviceRunLogic(ctx context.Context, s *svc.ServiceContext) *StartDeviceRunLogic {
	return &StartDeviceRunLogic{ctx: ctx, svcCtx: s}
}

// StartDeviceRun 提交启动指令。
func (l *StartDeviceRunLogic) StartDeviceRun(in *pb.OpsRunRequest) (*pb.OpsCommand, error) {
	if in == nil {
		return nil, opsBad
	}

	return dispatchCommand(l.ctx, l.svcCtx, in.Access, in.DeviceId, in.RequestId, "start", nil)
}
