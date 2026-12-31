// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package auth

import (
	"context"
	"math"

	"github.com/BotterJohnson/iot-szld-mic/api/internal/status"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/api/internal/types"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/identity"

	"github.com/zeromicro/go-zero/core/logx"
)

// CaptchaLogic 获取登录或注册专用的一次性图形。
type CaptchaLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取点选验证图
func NewCaptchaLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CaptchaLogic {
	return &CaptchaLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// Captcha 按实际连接来源申请图片，避免用转发头绕过限流。
func (l *CaptchaLogic) Captcha(req *types.CaptchaRequest, source string) (types.CaptchaData, error) {
	reply, err := l.svcCtx.Identity.CreateCaptcha(l.ctx, &identity.CreateCaptchaRequest{
		Purpose: req.Purpose, PreviousId: req.PreviousId, Source: source,
	})
	if err != nil {
		return types.CaptchaData{}, err
	}
	if reply.GetChallengeId() == "" || reply.GetImage() == "" || reply.GetExpiresAt() <= 0 {
		return types.CaptchaData{}, status.ErrUnavailable
	}
	return types.CaptchaData{ChallengeId: reply.ChallengeId, Image: reply.Image, ExpiresAt: reply.ExpiresAt}, nil
}

// captchaPoints 仅拒绝缺失或无法按 int32 传递的字段，点数、范围和顺序交给身份服务限流并原子消费。
func captchaPoints(challenge string, points []types.CaptchaPoint) ([]*identity.CaptchaPoint, error) {
	if challenge == "" || points == nil {
		return nil, status.ErrCaptcha
	}
	result := make([]*identity.CaptchaPoint, 0, len(points))
	for _, point := range points {
		if point.X == nil || point.Y == nil || *point.X < math.MinInt32 || *point.X > math.MaxInt32 || *point.Y < math.MinInt32 || *point.Y > math.MaxInt32 {
			return nil, status.ErrCaptcha
		}
		result = append(result, &identity.CaptchaPoint{X: int32(*point.X), Y: int32(*point.Y)})
	}
	return result, nil
}
