package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ClaimOtaTransferLogic 处理核权并领取一台设备的升级传输请求。
type ClaimOtaTransferLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewClaimOtaTransferLogic 绑定本次核权并领取一台设备的升级传输的依赖。
func NewClaimOtaTransferLogic(ctx context.Context, s *svc.ServiceContext) *ClaimOtaTransferLogic {
	return &ClaimOtaTransferLogic{ctx: ctx, svcCtx: s}
}

// ClaimOtaTransfer 核权并领取一台设备的升级传输。
func (l *ClaimOtaTransferLogic) ClaimOtaTransfer(in *pb.OtaClaim) (*pb.OtaTransfer, error) {
	if !svc.TrustedGateway(l.ctx) {
		return nil, status.Error(codes.Unauthenticated, "网关认证失败")
	}
	return otaCall(l.ctx, l.svcCtx, in, model.OtaStore.ClaimOtaTransfer)
}
