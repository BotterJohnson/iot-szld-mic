package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// UpdateLocationPolicyLogic 承接更新策略、总开关与月预算请求。
type UpdateLocationPolicyLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewUpdateLocationPolicyLogic 绑定设备服务及当次追踪上下文。
func NewUpdateLocationPolicyLogic(ctx context.Context, s *svc.ServiceContext) *UpdateLocationPolicyLogic {
	return &UpdateLocationPolicyLogic{ctx: ctx, svcCtx: s}
}

// UpdateLocationPolicy 更新策略、总开关与月预算，定位服务不可用时禁止继续。
func (l *UpdateLocationPolicyLogic) UpdateLocationPolicy(in *pb.LocationEditPolicy) (*pb.LocationSaved, error) {
	if in.GetAccess().GetActorId() <= 0 {
		return nil, status.Error(codes.PermissionDenied, "无定位授权")
	}
	if l.svcCtx == nil || l.svcCtx.Locations == nil {
		return nil, status.Error(codes.Unavailable, "定位服务不可用")
	}
	return l.svcCtx.Locations.UpdateLocationPolicy(l.ctx, in)
}
