package logic

import (
	"context"
	"strings"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// RecordDeviceHeartbeatLogic 承接可信网关提交有效心跳，可同时携带运行状态的请求。
type RecordDeviceHeartbeatLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewRecordDeviceHeartbeatLogic 为本次运维请求绑定上下文及设备服务。
func NewRecordDeviceHeartbeatLogic(ctx context.Context, s *svc.ServiceContext) *RecordDeviceHeartbeatLogic {
	return &RecordDeviceHeartbeatLogic{ctx: ctx, svcCtx: s}
}

// RecordDeviceHeartbeat 可信网关提交有效心跳，可同时携带运行状态。
func (l *RecordDeviceHeartbeatLogic) RecordDeviceHeartbeat(in *pb.OpsHeartbeatEvent) (*pb.OpsEventResult, error) {
	if !svc.TrustedGateway(l.ctx) {
		return nil, opsDenied
	}
	if in == nil {
		return nil, opsBad
	}

	at, ok := opsTime(in.ReceivedAtMs, in.Sequence)
	if !ok || in.HardwareCode != "" && !hardwareCode.MatchString(in.HardwareCode) || in.FirmwareVersion != "" && (!opsText(in.FirmwareVersion, 128) || in.FirmwareVersion != strings.TrimSpace(in.FirmwareVersion)) {
		return nil, opsBad
	}
	interval, retention, err := samplePolicy()
	if err != nil {
		return nil, err
	}
	return saveOpsEvent(l.ctx, l.svcCtx, model.OpsEvent{No: in.DeviceNo, At: at, Heartbeat: true, State: in.State, Hardware: strings.ToUpper(in.HardwareCode), Version: in.FirmwareVersion, SampleInterval: interval, Retention: retention})
}
