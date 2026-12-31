package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ReviewOtaTargetLogic 处理复核失败或版本不符的目标请求。
type ReviewOtaTargetLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewReviewOtaTargetLogic 绑定本次复核失败或版本不符的目标的依赖。
func NewReviewOtaTargetLogic(ctx context.Context, s *svc.ServiceContext) *ReviewOtaTargetLogic {
	return &ReviewOtaTargetLogic{ctx: ctx, svcCtx: s}
}

// ReviewOtaTarget 复核失败或版本不符的目标。
func (l *ReviewOtaTargetLogic) ReviewOtaTarget(in *pb.OtaTargetAction) (*pb.OtaSaved, error) {
	if in.GetAccess().GetActorId() <= 0 {
		return nil, status.Error(codes.PermissionDenied, "没有升级操作权限")
	}
	return otaCall(l.ctx, l.svcCtx, in, model.OtaStore.ReviewOtaTarget)
}
