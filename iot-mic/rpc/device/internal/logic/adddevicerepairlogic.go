package logic

import (
	"context"
	"strings"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// AddDeviceRepairLogic 承接追加故障维修记录的请求。
type AddDeviceRepairLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewAddDeviceRepairLogic 为本次运维请求绑定上下文及设备服务。
func NewAddDeviceRepairLogic(ctx context.Context, s *svc.ServiceContext) *AddDeviceRepairLogic {
	return &AddDeviceRepairLogic{ctx: ctx, svcCtx: s}
}

// AddDeviceRepair 追加故障维修记录。
func (l *AddDeviceRepairLogic) AddDeviceRepair(in *pb.OpsRepairRequest) (*pb.OpsResult, error) {
	if in == nil {
		return nil, opsBad
	}
	if !opsText(in.Detail, 2000) {
		return nil, opsBad
	}
	// 在故障单行锁内核对处理状态，关闭后禁止追加。
	return opsDevice(l.ctx, l.svcCtx, in.Access, in.DeviceId, false, func(o model.Operations) (*pb.OpsResult, error) {
		err := o.Repair(l.ctx, in.DeviceId, in.FaultId, in.Access.ActorId, strings.TrimSpace(in.Detail), "")
		return &pb.OpsResult{Id: in.FaultId}, err
	})
}
