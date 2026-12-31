package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// PreviewOtaLogic 处理预览升级目标并保存待放行批次请求。
type PreviewOtaLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewPreviewOtaLogic 绑定本次预览升级目标并保存待放行批次的依赖。
func NewPreviewOtaLogic(ctx context.Context, s *svc.ServiceContext) *PreviewOtaLogic {
	return &PreviewOtaLogic{ctx: ctx, svcCtx: s}
}

// PreviewOta 预览升级目标并保存待放行批次。
func (l *PreviewOtaLogic) PreviewOta(in *pb.OtaPreview) (*pb.OtaTaskView, error) {
	if in.GetAccess().GetActorId() <= 0 {
		return nil, status.Error(codes.PermissionDenied, "没有升级操作权限")
	}
	return otaCall(l.ctx, l.svcCtx, in, model.OtaStore.PreviewOta)
}
