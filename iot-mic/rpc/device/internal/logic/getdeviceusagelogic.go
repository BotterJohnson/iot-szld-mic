package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// GetDeviceUsageLogic 承接汇总并分页查询使用时段的请求。
type GetDeviceUsageLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewGetDeviceUsageLogic 为本次运维请求绑定上下文及设备服务。
func NewGetDeviceUsageLogic(ctx context.Context, s *svc.ServiceContext) *GetDeviceUsageLogic {
	return &GetDeviceUsageLogic{ctx: ctx, svcCtx: s}
}

// GetDeviceUsage 汇总并分页查询使用时段。
func (l *GetDeviceUsageLogic) GetDeviceUsage(in *pb.OpsListRequest) (*pb.OpsUsage, error) {
	if in == nil {
		return nil, opsBad
	}
	if !model.CanAccess(in.Access, in.DeviceId) {
		return nil, opsMissing
	}
	if !model.CanRead(in.Access, in.DeviceId, "running_state") {
		return nil, opsDenied
	}
	if !opsPage(in.Page, in.PageSize) {
		return nil, opsBad
	}
	// 汇总和分页读取使用时段，待核实的时段不计入总时长。
	return opsDevice(l.ctx, l.svcCtx, in.Access, in.DeviceId, true, func(o model.Operations) (*pb.OpsUsage, error) {
		return o.Usage(l.ctx, in.DeviceId, in.Page, in.PageSize)
	})
}
