package logic

import (
	"context"
	"slices"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/adminpolicy"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// AuthenticateLogic 提供当前账号和动作授权校验。
type AuthenticateLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewAuthenticateLogic 绑定本次请求上下文和身份服务依赖。
func NewAuthenticateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AuthenticateLogic {
	return &AuthenticateLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// Authenticate 空动作只查询本人最新权限，撤权后仍可刷新页面；业务动作逐次校验。
func (l *AuthenticateLogic) Authenticate(in *pb.AuthenticateRequest) (*pb.Profile, error) {
	id, err := l.svcCtx.Sessions.Resolve(l.ctx, in.GetAccessToken())
	if err != nil {
		return nil, authError(err)
	}
	p, err := l.svcCtx.Users.Profile(l.ctx, id)
	if err != nil {
		return nil, authError(err)
	}
	action := in.GetAction()
	if action != "" && !allowed(p, action) {
		return nil, status.Error(codes.PermissionDenied, "无访问权限")
	}
	// 目录写入同样需要实际角色和组来源，但不纳入完整管理员的必备动作。
	// 查询期间已经撤权时，拒绝继续分派。
	if action == "device_catalog.write" || (action != "account.view" && slices.Contains(adminpolicy.Actions(), action)) {
		if l.svcCtx.DB == nil {
			return nil, status.Error(codes.Unavailable, "授权来源不可用")
		}
		p.RoleIds, p.GroupIds, err = actionSources(l.ctx, l.svcCtx.DB, id, action)
		if err != nil {
			return nil, adminError(err)
		}
		if len(p.RoleIds) == 0 {
			return nil, status.Error(codes.PermissionDenied, "无访问权限")
		}
	}
	return p, nil
}
