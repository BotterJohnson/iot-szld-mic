package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ListLatestLocationsLogic 承接分页查询设备最新位置请求。
type ListLatestLocationsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewListLatestLocationsLogic 绑定设备服务及当次追踪上下文。
func NewListLatestLocationsLogic(ctx context.Context, s *svc.ServiceContext) *ListLatestLocationsLogic {
	return &ListLatestLocationsLogic{ctx: ctx, svcCtx: s}
}

// ListLatestLocations 分页查询设备最新位置，定位服务不可用时禁止继续。
func (l *ListLatestLocationsLogic) ListLatestLocations(in *pb.LocationMapQuery) (*pb.LocationMap, error) {
	if in.GetAccess().GetActorId() <= 0 {
		return nil, status.Error(codes.PermissionDenied, "无定位授权")
	}
	if l.svcCtx == nil || l.svcCtx.Locations == nil {
		return nil, status.Error(codes.Unavailable, "定位服务不可用")
	}
	return l.svcCtx.Locations.ListLatestLocations(l.ctx, in)
}
