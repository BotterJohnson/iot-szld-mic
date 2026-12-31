package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// ListDeviceFaultsLogic 承接分页查询人工故障反馈的请求。
type ListDeviceFaultsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewListDeviceFaultsLogic 为本次运维请求绑定上下文及设备服务。
func NewListDeviceFaultsLogic(ctx context.Context, s *svc.ServiceContext) *ListDeviceFaultsLogic {
	return &ListDeviceFaultsLogic{ctx: ctx, svcCtx: s}
}

// ListDeviceFaults 分页查询人工故障反馈。
func (l *ListDeviceFaultsLogic) ListDeviceFaults(in *pb.OpsListRequest) (*pb.OpsFaultList, error) {
	if in == nil {
		return nil, opsBad
	}
	if !opsPage(in.Page, in.PageSize) {
		return nil, opsBad
	}
	// 在同一数据库快照中查询人工故障总数和分页数据。
	return opsDevice(l.ctx, l.svcCtx, in.Access, in.DeviceId, true, func(o model.Operations) (*pb.OpsFaultList, error) {
		return o.Faults(l.ctx, in.DeviceId, in.Page, in.PageSize)
	})
}
