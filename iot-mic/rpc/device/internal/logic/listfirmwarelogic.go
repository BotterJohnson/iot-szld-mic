package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ListFirmwareLogic 处理查询固件版本请求。
type ListFirmwareLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewListFirmwareLogic 绑定本次查询固件版本的依赖。
func NewListFirmwareLogic(ctx context.Context, s *svc.ServiceContext) *ListFirmwareLogic {
	return &ListFirmwareLogic{ctx: ctx, svcCtx: s}
}

// ListFirmware 查询固件版本。
func (l *ListFirmwareLogic) ListFirmware(in *pb.OtaPage) (*pb.OtaFirmwares, error) {
	if in.GetAccess().GetActorId() <= 0 {
		return nil, status.Error(codes.PermissionDenied, "没有升级操作权限")
	}
	return otaCall(l.ctx, l.svcCtx, in, model.OtaStore.ListFirmware)
}
