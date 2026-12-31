package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// SetLocationSettingLogic 承接设置单机自动定位请求。
type SetLocationSettingLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewSetLocationSettingLogic 绑定设备服务及当次追踪上下文。
func NewSetLocationSettingLogic(ctx context.Context, s *svc.ServiceContext) *SetLocationSettingLogic {
	return &SetLocationSettingLogic{ctx: ctx, svcCtx: s}
}

// SetLocationSetting 设置单机自动定位，定位服务不可用时禁止继续。
func (l *SetLocationSettingLogic) SetLocationSetting(in *pb.LocationSet) (*pb.LocationSaved, error) {
	if in.GetAccess().GetActorId() <= 0 {
		return nil, status.Error(codes.PermissionDenied, "无定位授权")
	}
	if l.svcCtx == nil || l.svcCtx.Locations == nil {
		return nil, status.Error(codes.Unavailable, "定位服务不可用")
	}
	return l.svcCtx.Locations.SetLocationSetting(l.ctx, in)
}
