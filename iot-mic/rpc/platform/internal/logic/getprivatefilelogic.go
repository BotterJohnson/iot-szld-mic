package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// GetPrivateFileLogic 负责核对私有文件状态。
type GetPrivateFileLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewGetPrivateFileLogic 为本次文件请求绑定服务上下文。
func NewGetPrivateFileLogic(ctx context.Context, s *svc.ServiceContext) *GetPrivateFileLogic {
	return &GetPrivateFileLogic{ctx: ctx, svcCtx: s}
}

// GetPrivateFile 核对私有文件状态。
func (l *GetPrivateFileLogic) GetPrivateFile(in *pb.PrivateFileTarget) (*pb.PrivateFileInfo, error) {
	obj, err := filesObject(l.ctx, l.svcCtx, in, false)
	if err != nil {
		return nil, err
	}
	return obj.Info, nil
}
