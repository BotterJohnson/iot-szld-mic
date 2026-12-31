package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// CreateFirmwareLogic 处理登记已验证的固件请求。
type CreateFirmwareLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewCreateFirmwareLogic 绑定本次登记已验证的固件的依赖。
func NewCreateFirmwareLogic(ctx context.Context, s *svc.ServiceContext) *CreateFirmwareLogic {
	return &CreateFirmwareLogic{ctx: ctx, svcCtx: s}
}

// CreateFirmware 登记已验证的固件。
func (l *CreateFirmwareLogic) CreateFirmware(in *pb.OtaNewFirmware) (*pb.OtaSaved, error) {
	if in.GetAccess().GetActorId() <= 0 {
		return nil, status.Error(codes.PermissionDenied, "没有升级操作权限")
	}
	return otaCall(l.ctx, l.svcCtx, in, model.OtaStore.CreateFirmware)
}
