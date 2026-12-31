package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// RecordDeviceStateLogic 承接可信网关提交运行状态或模式变化，不刷新心跳的请求。
type RecordDeviceStateLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewRecordDeviceStateLogic 为本次运维请求绑定上下文及设备服务。
func NewRecordDeviceStateLogic(ctx context.Context, s *svc.ServiceContext) *RecordDeviceStateLogic {
	return &RecordDeviceStateLogic{ctx: ctx, svcCtx: s}
}

// RecordDeviceState 可信网关提交运行状态或模式变化，不刷新心跳。
func (l *RecordDeviceStateLogic) RecordDeviceState(in *pb.OpsStateEvent) (*pb.OpsEventResult, error) {
	if !svc.TrustedGateway(l.ctx) {
		return nil, opsDenied
	}
	if in == nil {
		return nil, opsBad
	}

	at, ok := opsTime(in.ReceivedAtMs, in.Sequence)
	if !ok {
		return nil, opsBad
	}
	return saveOpsEvent(l.ctx, l.svcCtx, model.OpsEvent{No: in.DeviceNo, At: at, State: in.State})
}
