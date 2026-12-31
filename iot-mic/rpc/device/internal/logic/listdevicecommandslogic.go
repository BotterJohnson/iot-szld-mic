package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// ListDeviceCommandsLogic 承接按请求号回查或分页查询通信记录的请求。
type ListDeviceCommandsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewListDeviceCommandsLogic 为本次运维请求绑定上下文及设备服务。
func NewListDeviceCommandsLogic(ctx context.Context, s *svc.ServiceContext) *ListDeviceCommandsLogic {
	return &ListDeviceCommandsLogic{ctx: ctx, svcCtx: s}
}

// ListDeviceCommands 按请求号回查或分页查询通信记录。
func (l *ListDeviceCommandsLogic) ListDeviceCommands(in *pb.OpsCommandsRequest) (*pb.OpsCommandList, error) {
	if in == nil {
		return nil, opsBad
	}
	if !opsPage(in.Page, in.PageSize) || in.RequestId != "" && !opsRequestID.MatchString(in.RequestId) {
		return nil, opsBad
	}
	// 按已获授权的设备限定请求号的查询范围。
	return opsDevice(l.ctx, l.svcCtx, in.Access, in.DeviceId, true, func(o model.Operations) (*pb.OpsCommandList, error) {
		return o.Commands(l.ctx, in.DeviceId, in.RequestId, in.Page, in.PageSize)
	})
}
