// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package auth

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
	"go.opentelemetry.io/otel/trace"

	"github.com/zeromicro/go-zero/core/logx"
)

// LogoutLogic 协调会话撤销与平台退出审计。
type LogoutLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 退出管理端
func NewLogoutLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LogoutLogic {
	return &LogoutLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// Logout 先注销会话再写审计。注销已确认时即使审计不可用也须删除 Cookie。
func (l *LogoutLogic) Logout(token, access string) (bool, error) {
	result, err := l.svcCtx.Identity.Logout(l.ctx, &identity.LogoutRequest{SessionToken: token, AccessToken: access})
	if err != nil {
		return false, err
	}
	if result.GetUserId() <= 0 {
		return false, status.ErrUnavailable
	}
	_, err = l.svcCtx.Platform.RecordLogout(l.ctx, &platform.RecordLogoutRequest{UserId: result.UserId, RequestId: trace.SpanContextFromContext(l.ctx).TraceID().String()})
	if err != nil {
		return true, status.ErrUnavailable
	}
	return true, nil
}
