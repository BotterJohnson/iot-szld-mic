package logic

import (
	"context"
	"slices"
	"strings"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// ReportDeviceFaultLogic 承接登记人工故障和已核验的私有图片的请求。
type ReportDeviceFaultLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewReportDeviceFaultLogic 为本次运维请求绑定上下文及设备服务。
func NewReportDeviceFaultLogic(ctx context.Context, s *svc.ServiceContext) *ReportDeviceFaultLogic {
	return &ReportDeviceFaultLogic{ctx: ctx, svcCtx: s}
}

// ReportDeviceFault 登记人工故障和已核验的私有图片。
func (l *ReportDeviceFaultLogic) ReportDeviceFault(in *pb.OpsReportRequest) (*pb.OpsResult, error) {
	if in == nil {
		return nil, opsBad
	}
	if !opsText(in.Description, 2000) || len(in.FileIds) > 9 {
		return nil, opsBad
	}
	for i, file := range in.FileIds {
		if slices.Contains(in.FileIds[:i], file) {
			return nil, opsBad
		}
	}
	// 图片校验或建立关联失败时，故障单一并回滚。
	return opsDevice(l.ctx, l.svcCtx, in.Access, in.DeviceId, false, func(o model.Operations) (*pb.OpsResult, error) {
		id, err := o.Report(l.ctx, in.DeviceId, in.Access.ActorId, strings.TrimSpace(in.Description), in.FileIds)
		return &pb.OpsResult{Id: id}, err
	})
}
