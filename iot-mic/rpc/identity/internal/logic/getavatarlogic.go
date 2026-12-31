package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// GetAvatarLogic 读取头像引用或核验上传权限。
type GetAvatarLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewGetAvatarLogic 绑定本次头像请求和身份服务依赖。
func NewGetAvatarLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetAvatarLogic {
	return &GetAvatarLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// GetAvatar 核验访问权限并查找头像。
func (l *GetAvatarLogic) GetAvatar(in *pb.GetAvatarRequest) (*pb.AvatarReply, error) {
	if in == nil {
		return nil, status.Error(codes.InvalidArgument, "缺少头像请求")
	}
	return lookupAvatar(l.ctx, l.svcCtx, in.ActorId, in.TargetId, in.Client, in.ForUpdate)
}
