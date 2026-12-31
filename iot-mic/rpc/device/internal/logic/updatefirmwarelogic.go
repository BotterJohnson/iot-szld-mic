package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// UpdateFirmwareLogic 处理维护固件及启用状态请求。
type UpdateFirmwareLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewUpdateFirmwareLogic 绑定本次维护固件及启用状态的依赖。
func NewUpdateFirmwareLogic(ctx context.Context, s *svc.ServiceContext) *UpdateFirmwareLogic {
	return &UpdateFirmwareLogic{ctx: ctx, svcCtx: s}
}

// UpdateFirmware 维护固件及启用状态。
func (l *UpdateFirmwareLogic) UpdateFirmware(in *pb.OtaEditFirmware) (*pb.OtaSaved, error) {
	if in.GetAccess().GetActorId() <= 0 {
		return nil, status.Error(codes.PermissionDenied, "没有升级操作权限")
	}
	return otaCall(l.ctx, l.svcCtx, in, model.OtaStore.UpdateFirmware)
}
