package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// GetLocationSettingLogic 承接查询设备定位设置请求。
type GetLocationSettingLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewGetLocationSettingLogic 绑定设备服务及当次追踪上下文。
func NewGetLocationSettingLogic(ctx context.Context, s *svc.ServiceContext) *GetLocationSettingLogic {
	return &GetLocationSettingLogic{ctx: ctx, svcCtx: s}
}

// GetLocationSetting 查询设备定位设置，定位服务不可用时禁止继续。
func (l *GetLocationSettingLogic) GetLocationSetting(in *pb.LocationDevice) (*pb.LocationSetting, error) {
	if in.GetAccess().GetActorId() <= 0 {
		return nil, status.Error(codes.PermissionDenied, "无定位授权")
	}
	if l.svcCtx == nil || l.svcCtx.Locations == nil {
		return nil, status.Error(codes.Unavailable, "定位服务不可用")
	}
	return l.svcCtx.Locations.GetLocationSetting(l.ctx, in)
}
