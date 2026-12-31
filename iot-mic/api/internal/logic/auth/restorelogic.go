// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package auth

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"

	"github.com/zeromicro/go-zero/core/logx"
)

// RestoreLogic 负责恢复指定的浏览器会话。
type RestoreLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 恢复管理端会话
func NewRestoreLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RestoreLogic {
	return &RestoreLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// Restore 仅使用 Cookie 中的会话凭证，过期时间由身份服务决定。
func (l *RestoreLogic) Restore(token string) (*identity.SessionReply, error) {
	return l.svcCtx.Identity.Restore(l.ctx, &identity.RestoreRequest{SessionToken: token})
}
