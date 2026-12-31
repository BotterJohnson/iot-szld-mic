package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ReleaseOtaBatchLogic 处理放行或继续灰度批次请求。
type ReleaseOtaBatchLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewReleaseOtaBatchLogic 绑定本次放行或继续灰度批次的依赖。
func NewReleaseOtaBatchLogic(ctx context.Context, s *svc.ServiceContext) *ReleaseOtaBatchLogic {
	return &ReleaseOtaBatchLogic{ctx: ctx, svcCtx: s}
}

// ReleaseOtaBatch 放行或继续灰度批次。
func (l *ReleaseOtaBatchLogic) ReleaseOtaBatch(in *pb.OtaTargetAction) (*pb.OtaSaved, error) {
	if in.GetAccess().GetActorId() <= 0 {
		return nil, status.Error(codes.PermissionDenied, "没有升级操作权限")
	}
	return otaCall(l.ctx, l.svcCtx, in, model.OtaStore.ReleaseOtaBatch)
}
