package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// DecideLocationReviewLogic 承接确认迁移或位置未变请求。
type DecideLocationReviewLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewDecideLocationReviewLogic 绑定设备服务及当次追踪上下文。
func NewDecideLocationReviewLogic(ctx context.Context, s *svc.ServiceContext) *DecideLocationReviewLogic {
	return &DecideLocationReviewLogic{ctx: ctx, svcCtx: s}
}

// DecideLocationReview 确认迁移或位置未变，定位服务不可用时禁止继续。
func (l *DecideLocationReviewLogic) DecideLocationReview(in *pb.LocationDecision) (*pb.LocationSaved, error) {
	if in.GetAccess().GetActorId() <= 0 {
		return nil, status.Error(codes.PermissionDenied, "无定位授权")
	}
	if l.svcCtx == nil || l.svcCtx.Locations == nil {
		return nil, status.Error(codes.Unavailable, "定位服务不可用")
	}
	return l.svcCtx.Locations.DecideLocationReview(l.ctx, in)
}
