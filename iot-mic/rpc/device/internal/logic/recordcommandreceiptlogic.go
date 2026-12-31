package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// RecordCommandReceiptLogic 承接按请求号记录通信网关的实际发送、应答、失败或超时的请求。
type RecordCommandReceiptLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewRecordCommandReceiptLogic 为本次运维请求绑定上下文及设备服务。
func NewRecordCommandReceiptLogic(ctx context.Context, s *svc.ServiceContext) *RecordCommandReceiptLogic {
	return &RecordCommandReceiptLogic{ctx: ctx, svcCtx: s}
}

// RecordCommandReceipt 按请求号记录通信网关的实际发送、应答、失败或超时。
func (l *RecordCommandReceiptLogic) RecordCommandReceipt(in *pb.OpsReceipt) (*pb.OpsEventResult, error) {
	if !svc.TrustedGateway(l.ctx) {
		return nil, opsDenied
	}
	if in == nil {
		return nil, opsBad
	}
	if !validReceipt(in) {
		return nil, opsBad
	}
	// 从网关取得的证据与已有流水合并，禁止重复回执逆转最终状态。
	return opsTx(l.ctx, l.svcCtx, false, func(o model.Operations) (*pb.OpsEventResult, error) {
		applied, err := o.Settle(l.ctx, in)
		return &pb.OpsEventResult{Applied: applied}, err
	})
}
