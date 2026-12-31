package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// RemoveAvatarLogic 解除头像关联并保留原文件。
type RemoveAvatarLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewRemoveAvatarLogic 绑定本次头像请求和身份服务依赖。
func NewRemoveAvatarLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RemoveAvatarLogic {
	return &RemoveAvatarLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// RemoveAvatar 解除指定账号的头像绑定。
func (l *RemoveAvatarLogic) RemoveAvatar(in *pb.RemoveAvatarRequest) (*pb.AvatarReply, error) {
	if in == nil {
		return nil, status.Error(codes.InvalidArgument, "缺少头像请求")
	}
	return changeAvatar(l.ctx, l.svcCtx, in.ActorId, in.TargetId, in.Client, nil)
}
