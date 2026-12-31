package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// StoreDeviceFileLogic 处理上传设备私有文件请求。
type StoreDeviceFileLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewStoreDeviceFileLogic 绑定本次上传设备私有文件的依赖。
func NewStoreDeviceFileLogic(ctx context.Context, s *svc.ServiceContext) *StoreDeviceFileLogic {
	return &StoreDeviceFileLogic{ctx: ctx, svcCtx: s}
}

// StoreDeviceFile 上传设备私有文件。
func (l *StoreDeviceFileLogic) StoreDeviceFile(in *pb.StoreDeviceFileRequest) (*pb.StoredDeviceFile, error) {
	return uploadDeviceFile(l.ctx, l.svcCtx, in)
}
