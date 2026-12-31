// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package auth

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"

	"github.com/zeromicro/go-zero/core/logx"
)

// RegisterLogic 通过身份服务申请待审批的管理端账号。
type RegisterLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 申请管理端账号
func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// Register 只提交一次申请，不自动登录，也不将客户端权限字段传给身份服务。
func (l *RegisterLogic) Register(req *types.RegisterRequest, source string) (types.RegisterData, error) {
	points, err := captchaPoints(req.ChallengeId, req.Points)
	if err != nil {
		return types.RegisterData{}, err
	}
	reply, err := l.svcCtx.Identity.Register(l.ctx, &identity.RegisterRequest{
		Username: req.Username, Password: req.Password, Source: source, ChallengeId: req.ChallengeId, Points: points,
	}, svc.PasswordCallTimeout())
	if err != nil {
		return types.RegisterData{}, err
	}
	if !reply.GetPendingApproval() {
		return types.RegisterData{}, status.ErrUnavailable
	}
	return types.RegisterData{PendingApproval: true}, nil
}
