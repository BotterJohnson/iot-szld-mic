package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ListLocationPoliciesLogic 承接分页查询定位策略与当月用量请求。
type ListLocationPoliciesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewListLocationPoliciesLogic 绑定设备服务及当次追踪上下文。
func NewListLocationPoliciesLogic(ctx context.Context, s *svc.ServiceContext) *ListLocationPoliciesLogic {
	return &ListLocationPoliciesLogic{ctx: ctx, svcCtx: s}
}

// ListLocationPolicies 分页查询定位策略与当月用量，定位服务不可用时禁止继续。
func (l *ListLocationPoliciesLogic) ListLocationPolicies(in *pb.LocationPage) (*pb.LocationPolicies, error) {
	if in.GetAccess().GetActorId() <= 0 {
		return nil, status.Error(codes.PermissionDenied, "无定位授权")
	}
	if l.svcCtx == nil || l.svcCtx.Locations == nil {
		return nil, status.Error(codes.Unavailable, "定位服务不可用")
	}
	return l.svcCtx.Locations.ListLocationPolicies(l.ctx, in)
}
