package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// GetDeviceSnapshotLogic 承接读取设备运行快照的请求。
type GetDeviceSnapshotLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewGetDeviceSnapshotLogic 为本次运维请求绑定上下文及设备服务。
func NewGetDeviceSnapshotLogic(ctx context.Context, s *svc.ServiceContext) *GetDeviceSnapshotLogic {
	return &GetDeviceSnapshotLogic{ctx: ctx, svcCtx: s}
}

// GetDeviceSnapshot 读取设备运行快照。
func (l *GetDeviceSnapshotLogic) GetDeviceSnapshot(in *pb.OpsDeviceRequest) (*pb.OpsSnapshot, error) {
	if in == nil {
		return nil, opsBad
	}

	// 按同一设备授权裁剪心跳、版本和运行字段。
	return opsDevice(l.ctx, l.svcCtx, in.Access, in.DeviceId, true, func(o model.Operations) (*pb.OpsSnapshot, error) {
		return o.Snapshot(l.ctx, in.Access, in.DeviceId)
	})
}
