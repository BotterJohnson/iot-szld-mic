package logic

import (
	"context"
	"database/sql"
	"errors"
	"slices"

	"github.com/BotterJohnson/iot-szld-mic/internal/devicepolicy"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/adminpolicy"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/session"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// authError 将基础设施故障与无效凭据区分，不向外部传递连接信息。
func authError(err error) error {
	switch {
	case errors.Is(err, session.ErrInvalid), errors.Is(err, sql.ErrNoRows):
		return status.Error(codes.Unauthenticated, "会话失效")
	case errors.Is(err, session.ErrConflict):
		return status.Error(codes.FailedPrecondition, "会话不一致")
	case errors.Is(err, session.ErrLimited):
		return status.Error(codes.ResourceExhausted, "请稍后再试")
	default:
		return status.Error(codes.Unavailable, "身份服务暂不可用")
	}
}

// authorizedProfile 仅在登录和恢复会话时拒绝空授权，隐藏菜单不影响接口权限。
func authorizedProfile(ctx context.Context, deps *svc.ServiceContext, id int64) (*pb.Profile, error) {
	p, err := deps.Users.Profile(ctx, id)
	if err != nil {
		return nil, authError(err)
	}
	if len(p.Roles) == 0 || len(p.Permissions) == 0 {
		return nil, status.Error(codes.PermissionDenied, "无访问权限")
	}
	return p, nil
}

// allowed 只认可已接入的动作，来源网络须由数据库确认同一角色同时持有两项权限。
func allowed(p *pb.Profile, action string) bool {
	if len(p.Roles) == 0 || !slices.Contains(p.Permissions, action) {
		return false
	}
	switch action {
	case "account.view", "login_log.view":
		return true
	case "login_log.source":
		return slices.Contains(p.Permissions, "login_log.view")
	default:
		return devicepolicy.Scoped(action) || devicepolicy.System(action) || slices.Contains(adminpolicy.Actions(), action)
	}
}

// sessionReply 仅供内部 RPC 返回 Cookie 凭据，两个过期时间均采用 Unix 秒。
func sessionReply(p *pb.Profile, t session.Tokens) *pb.SessionReply {
	return &pb.SessionReply{
		Profile: p, AccessToken: t.AccessToken, AccessExpiresAt: t.AccessExpiresAt.Unix(),
		SessionToken: t.SessionToken, SessionExpiresAt: t.SessionExpiresAt.Unix(),
	}
}
