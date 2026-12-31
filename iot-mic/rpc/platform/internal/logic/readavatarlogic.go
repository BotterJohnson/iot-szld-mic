package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

// ReadAvatarLogic 处理身份服务已授权的头像读取。
type ReadAvatarLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewReadAvatarLogic 绑定本次读取的请求上下文和平台依赖。
func NewReadAvatarLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReadAvatarLogic {
	return &ReadAvatarLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ReadAvatar 按账号范围读取已绑定的头像。
func (l *ReadAvatarLogic) ReadAvatar(in *pb.ReadAvatarRequest) (*pb.AvatarContent, error) {
	return readAvatar(l.ctx, l.svcCtx, in)
}
