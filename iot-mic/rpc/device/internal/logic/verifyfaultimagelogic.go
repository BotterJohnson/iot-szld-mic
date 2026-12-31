package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// VerifyFaultImageLogic 承接按设备范围和故障图片关联核验读取权限的请求。
type VerifyFaultImageLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewVerifyFaultImageLogic 为本次运维请求绑定上下文及设备服务。
func NewVerifyFaultImageLogic(ctx context.Context, s *svc.ServiceContext) *VerifyFaultImageLogic {
	return &VerifyFaultImageLogic{ctx: ctx, svcCtx: s}
}

// VerifyFaultImage 按设备范围和故障图片关联核验读取权限。
func (l *VerifyFaultImageLogic) VerifyFaultImage(in *pb.VerifyFaultImageRequest) (*pb.VerifyFaultImageReply, error) {
	if in == nil {
		return nil, opsBad
	}

	// 图片编号必须与已获授权的设备通过同一故障单关联。
	return opsDevice(l.ctx, l.svcCtx, in.Access, in.DeviceId, true, func(o model.Operations) (*pb.VerifyFaultImageReply, error) {
		allowed, err := o.VerifyImage(l.ctx, in.DeviceId, in.FileId)
		return &pb.VerifyFaultImageReply{Allowed: allowed}, err
	})
}
