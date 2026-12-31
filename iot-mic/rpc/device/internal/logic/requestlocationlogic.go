package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// RequestLocationLogic 承接按请求号发起手动定位请求。
type RequestLocationLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewRequestLocationLogic 绑定设备服务及当次追踪上下文。
func NewRequestLocationLogic(ctx context.Context, s *svc.ServiceContext) *RequestLocationLogic {
	return &RequestLocationLogic{ctx: ctx, svcCtx: s}
}

// RequestLocation 按请求号发起手动定位，定位服务不可用时禁止继续。
func (l *RequestLocationLogic) RequestLocation(in *pb.LocationManual) (*pb.LocationTask, error) {
	if in.GetAccess().GetActorId() <= 0 {
		return nil, status.Error(codes.PermissionDenied, "无定位授权")
	}
	if l.svcCtx == nil || l.svcCtx.Locations == nil {
		return nil, status.Error(codes.Unavailable, "定位服务不可用")
	}
	return l.svcCtx.Locations.RequestLocation(l.ctx, in)
}
