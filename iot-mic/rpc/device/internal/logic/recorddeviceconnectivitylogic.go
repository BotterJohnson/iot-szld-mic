package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// RecordDeviceConnectivityLogic 承接可信网关提交真实在线、离线或未知事件的请求。
type RecordDeviceConnectivityLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewRecordDeviceConnectivityLogic 为本次运维请求绑定上下文及设备服务。
func NewRecordDeviceConnectivityLogic(ctx context.Context, s *svc.ServiceContext) *RecordDeviceConnectivityLogic {
	return &RecordDeviceConnectivityLogic{ctx: ctx, svcCtx: s}
}

// RecordDeviceConnectivity 可信网关提交真实在线、离线或未知事件。
func (l *RecordDeviceConnectivityLogic) RecordDeviceConnectivity(in *pb.OpsConnectivityEvent) (*pb.OpsEventResult, error) {
	if !svc.TrustedGateway(l.ctx) {
		return nil, opsDenied
	}
	if in == nil {
		return nil, opsBad
	}
	at, ok := opsTime(in.ReceivedAtMs, in.Sequence)
	if !ok || !opsText(in.DeviceNo, 128) || in.State != "online" && in.State != "offline" && in.State != "unknown" {
		return nil, opsBad
	}
	// 连接变化和心跳按同一设备行锁串行处理。
	return opsTx(l.ctx, l.svcCtx, false, func(o model.Operations) (*pb.OpsEventResult, error) {
		applied, err := o.Connectivity(l.ctx, in.DeviceNo, at, in.State)
		return &pb.OpsEventResult{Applied: applied}, err
	})
}
