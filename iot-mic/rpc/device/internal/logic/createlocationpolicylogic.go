package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// CreateLocationPolicyLogic 承接新建定位策略请求。
type CreateLocationPolicyLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewCreateLocationPolicyLogic 绑定设备服务及当次追踪上下文。
func NewCreateLocationPolicyLogic(ctx context.Context, s *svc.ServiceContext) *CreateLocationPolicyLogic {
	return &CreateLocationPolicyLogic{ctx: ctx, svcCtx: s}
}

// CreateLocationPolicy 新建定位策略，定位服务不可用时禁止继续。
func (l *CreateLocationPolicyLogic) CreateLocationPolicy(in *pb.LocationNewPolicy) (*pb.LocationSaved, error) {
	if in.GetAccess().GetActorId() <= 0 {
		return nil, status.Error(codes.PermissionDenied, "无定位授权")
	}
	if l.svcCtx == nil || l.svcCtx.Locations == nil {
		return nil, status.Error(codes.Unavailable, "定位服务不可用")
	}
	return l.svcCtx.Locations.CreateLocationPolicy(l.ctx, in)
}
