// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package auth

import (
	"context"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/platform"
	"go.opentelemetry.io/otel/trace"
	"net/netip"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

// LoginLogic 协调身份核验、平台登录审计及会话回滚。
type LoginLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 登录管理端
func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// Login 在返回凭证之前确认审计已落库。失败账号和停用账号对外统一返回 401。
func (l *LoginLogic) Login(req *types.LoginRequest, ip string) (*identity.SessionReply, error) {
	points, err := captchaPoints(req.ChallengeId, req.Points)
	if err != nil {
		return nil, err
	}
	reply, err := l.svcCtx.Identity.Login(l.ctx, &identity.LoginRequest{
		Username: req.Username, Password: req.Password, Source: ip, ChallengeId: req.ChallengeId, Points: points,
	}, svc.PasswordCallTimeout())
	audit := &platform.RecordLoginRequest{Source: maskedNetwork(ip), RequestId: trace.SpanContextFromContext(l.ctx).TraceID().String(), Result: "denied"}
	if err == nil {
		switch reply.GetResult() {
		case "success":
			if reply.GetUserId() <= 0 || reply.GetSession().GetProfile().GetUserId() != reply.GetUserId() {
				return nil, status.ErrUnavailable
			}
		case "failure", "denied":
			err = status.ErrUnauthorized
		default:
			return nil, status.ErrUnavailable
		}
		audit.Result, audit.UserId = reply.Result, reply.UserId
	}
	if _, auditErr := l.svcCtx.Platform.RecordLogin(l.ctx, audit); auditErr != nil {
		if audit.Result == "success" {
			// 即使原请求已取消，仍给撤销一次独立的短时限，不重试结果未知的写请求。
			ctx, cancel := context.WithTimeout(context.WithoutCancel(l.ctx), time.Second)
			defer cancel()
			if _, rollbackErr := l.svcCtx.Identity.Logout(ctx, &identity.LogoutRequest{AccessToken: reply.Session.AccessToken, SessionToken: reply.Session.SessionToken}); rollbackErr != nil {
				l.Error("登录审计失败，撤销结果待核对")
			}
		}
		return nil, status.ErrUnavailable
	}
	if err != nil {
		return nil, err
	}
	return reply.Session, nil
}

// maskedNetwork 审计仅保存 IPv4 /24 或 IPv6 /64，不发送原始地址。
func maskedNetwork(ip string) string {
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return ""
	}
	addr = addr.Unmap()
	bits := 64
	if addr.Is4() {
		bits = 24
	}
	return netip.PrefixFrom(addr, bits).Masked().String()
}
