package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ListLocationTasksLogic 承接查询设备定位任务请求。
type ListLocationTasksLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewListLocationTasksLogic 绑定设备服务及当次追踪上下文。
func NewListLocationTasksLogic(ctx context.Context, s *svc.ServiceContext) *ListLocationTasksLogic {
	return &ListLocationTasksLogic{ctx: ctx, svcCtx: s}
}

// ListLocationTasks 查询设备定位任务，定位服务不可用时禁止继续。
func (l *ListLocationTasksLogic) ListLocationTasks(in *pb.LocationTaskQuery) (*pb.LocationTasks, error) {
	if in.GetAccess().GetActorId() <= 0 {
		return nil, status.Error(codes.PermissionDenied, "无定位授权")
	}
	if l.svcCtx == nil || l.svcCtx.Locations == nil {
		return nil, status.Error(codes.Unavailable, "定位服务不可用")
	}
	return l.svcCtx.Locations.ListLocationTasks(l.ctx, in)
}
