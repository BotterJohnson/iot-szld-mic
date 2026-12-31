package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// ApplyDeviceModeLogic 承接提交模式切换指令的请求。
type ApplyDeviceModeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewApplyDeviceModeLogic 为本次运维请求绑定上下文及设备服务。
func NewApplyDeviceModeLogic(ctx context.Context, s *svc.ServiceContext) *ApplyDeviceModeLogic {
	return &ApplyDeviceModeLogic{ctx: ctx, svcCtx: s}
}

// ApplyDeviceMode 提交模式切换指令。
func (l *ApplyDeviceModeLogic) ApplyDeviceMode(in *pb.OpsModeRequest) (*pb.OpsCommand, error) {
	if in == nil {
		return nil, opsBad
	}

	return dispatchCommand(l.ctx, l.svcCtx, in.Access, in.DeviceId, in.RequestId, "mode", in.ModeValue)
}
