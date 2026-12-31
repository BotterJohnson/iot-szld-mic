package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// GetDeviceLogic 处理单台设备的档案与最近上报查询。
type GetDeviceLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewGetDeviceLogic 绑定详情请求的上下文及设备依赖。
func NewGetDeviceLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetDeviceLogic {
	return &GetDeviceLogic{ctx: ctx, svcCtx: svcCtx}
}

// GetDevice 保留历史零值和负数主键，按本次授权范围查询该设备。
func (l *GetDeviceLogic) GetDevice(in *pb.GetDeviceRequest) (*pb.DeviceDetail, error) {
	detail, err := l.svcCtx.Devices.Detail(l.ctx, in)
	if err != nil {
		return nil, deviceQueryError(err)
	}
	return detail, nil
}
