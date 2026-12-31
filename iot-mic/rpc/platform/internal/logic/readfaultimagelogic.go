package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// ReadFaultImageLogic 处理读取已绑定的故障图片请求。
type ReadFaultImageLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewReadFaultImageLogic 绑定本次读取已绑定的故障图片的依赖。
func NewReadFaultImageLogic(ctx context.Context, s *svc.ServiceContext) *ReadFaultImageLogic {
	return &ReadFaultImageLogic{ctx: ctx, svcCtx: s}
}

// ReadFaultImage 读取已绑定的故障图片。
func (l *ReadFaultImageLogic) ReadFaultImage(in *pb.ReadFaultImageRequest) (*pb.FaultImageContent, error) {
	data, mime, _, err := readDeviceFile(l.ctx, l.svcCtx, in.GetFileId(), nil)
	if err != nil {
		return nil, err
	}
	return &pb.FaultImageContent{Content: data, Mime: mime}, nil
}
