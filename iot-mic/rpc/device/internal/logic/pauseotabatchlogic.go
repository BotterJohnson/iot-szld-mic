package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// PauseOtaBatchLogic 处理暂停后续领取请求。
type PauseOtaBatchLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewPauseOtaBatchLogic 绑定本次暂停后续领取的依赖。
func NewPauseOtaBatchLogic(ctx context.Context, s *svc.ServiceContext) *PauseOtaBatchLogic {
	return &PauseOtaBatchLogic{ctx: ctx, svcCtx: s}
}

// PauseOtaBatch 暂停后续领取。
func (l *PauseOtaBatchLogic) PauseOtaBatch(in *pb.OtaTargetAction) (*pb.OtaSaved, error) {
	if in.GetAccess().GetActorId() <= 0 {
		return nil, status.Error(codes.PermissionDenied, "没有升级操作权限")
	}
	return otaCall(l.ctx, l.svcCtx, in, model.OtaStore.PauseOtaBatch)
}
