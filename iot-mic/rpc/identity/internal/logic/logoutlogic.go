package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

// LogoutLogic 只注销指定会话，返回审计所需的用户标识。
type LogoutLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewLogoutLogic 绑定本次请求上下文和身份服务依赖。
func NewLogoutLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LogoutLogic {
	return &LogoutLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// Logout 只注销指定会话，返回审计所需的用户标识。
func (l *LogoutLogic) Logout(in *pb.LogoutRequest) (*pb.LogoutReply, error) {
	id, err := l.svcCtx.Sessions.Logout(l.ctx, in.GetAccessToken(), in.GetSessionToken())
	if err != nil {
		return nil, authError(err)
	}
	// 注销已经完成，只使用 Redis 原子返回的可信 ID，避免额外查库失败丢失审计。
	return &pb.LogoutReply{UserId: id}, nil
}
