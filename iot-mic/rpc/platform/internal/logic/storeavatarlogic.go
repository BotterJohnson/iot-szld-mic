package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

// StoreAvatarLogic 处理身份管理入口的头像上传。
type StoreAvatarLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewStoreAvatarLogic 绑定本次上传的请求上下文和平台依赖。
func NewStoreAvatarLogic(ctx context.Context, svcCtx *svc.ServiceContext) *StoreAvatarLogic {
	return &StoreAvatarLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// StoreAvatar 校验并保存头像。
func (l *StoreAvatarLogic) StoreAvatar(in *pb.StoreAvatarRequest) (*pb.StoredAvatar, error) {
	return storeAvatar(l.ctx, l.svcCtx, in)
}
