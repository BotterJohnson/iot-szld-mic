package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ReportOtaProgressLogic 处理记录可信网关的传输进度请求。
type ReportOtaProgressLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewReportOtaProgressLogic 绑定本次记录可信网关的传输进度的依赖。
func NewReportOtaProgressLogic(ctx context.Context, s *svc.ServiceContext) *ReportOtaProgressLogic {
	return &ReportOtaProgressLogic{ctx: ctx, svcCtx: s}
}

// ReportOtaProgress 记录可信网关的传输进度。
func (l *ReportOtaProgressLogic) ReportOtaProgress(in *pb.OtaProgress) (*pb.OtaSaved, error) {
	if !svc.TrustedGateway(l.ctx) {
		return nil, status.Error(codes.Unauthenticated, "网关认证失败")
	}
	return otaCall(l.ctx, l.svcCtx, in, model.OtaStore.ReportOtaProgress)
}
