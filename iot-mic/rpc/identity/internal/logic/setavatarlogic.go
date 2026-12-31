package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// SetAvatarLogic 绑定平台上传结果并返回实际变更。
type SetAvatarLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewSetAvatarLogic 绑定本次头像请求和身份服务依赖。
func NewSetAvatarLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetAvatarLogic {
	return &SetAvatarLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// SetAvatar 绑定已存储的头像。
func (l *SetAvatarLogic) SetAvatar(in *pb.SetAvatarRequest) (*pb.AvatarReply, error) {
	if in == nil {
		return nil, status.Error(codes.InvalidArgument, "缺少头像请求")
	}
	return changeAvatar(l.ctx, l.svcCtx, in.ActorId, in.TargetId, in.Client, &in.ObjectKey)
}
