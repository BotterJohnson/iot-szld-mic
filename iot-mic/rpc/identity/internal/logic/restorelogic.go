package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

// RestoreLogic 通过 Cookie 恢复原会话，重新读取授权。
type RestoreLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewRestoreLogic 绑定本次请求上下文和身份服务依赖。
func NewRestoreLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RestoreLogic {
	return &RestoreLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// Restore 通过 Cookie 恢复原会话，重新读取授权。
func (l *RestoreLogic) Restore(in *pb.RestoreRequest) (*pb.SessionReply, error) {
	tokens, err := l.svcCtx.Sessions.Restore(l.ctx, in.GetSessionToken())
	if err != nil {
		return nil, authError(err)
	}
	p, err := authorizedProfile(l.ctx, l.svcCtx, tokens.UserID)
	if err != nil {
		return nil, err
	}
	return sessionReply(p, tokens), nil
}
