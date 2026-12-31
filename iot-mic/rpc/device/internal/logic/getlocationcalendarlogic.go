package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// GetLocationCalendarLogic 承接查询九十天定位日历请求。
type GetLocationCalendarLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewGetLocationCalendarLogic 绑定设备服务及当次追踪上下文。
func NewGetLocationCalendarLogic(ctx context.Context, s *svc.ServiceContext) *GetLocationCalendarLogic {
	return &GetLocationCalendarLogic{ctx: ctx, svcCtx: s}
}

// GetLocationCalendar 查询九十天定位日历，定位服务不可用时禁止继续。
func (l *GetLocationCalendarLogic) GetLocationCalendar(in *pb.LocationDevice) (*pb.LocationCalendar, error) {
	if in.GetAccess().GetActorId() <= 0 {
		return nil, status.Error(codes.PermissionDenied, "无定位授权")
	}
	if l.svcCtx == nil || l.svcCtx.Locations == nil {
		return nil, status.Error(codes.Unavailable, "定位服务不可用")
	}
	return l.svcCtx.Locations.GetLocationCalendar(l.ctx, in)
}
