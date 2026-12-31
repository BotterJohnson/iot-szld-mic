package logic

import (
	"context"
	"errors"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/captcha"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// captchaError 对错误答案、过期和已消费的挑战统一提示，拒绝透出验证码内部状态。
func captchaError(err error) error {
	switch {
	case errors.Is(err, captcha.ErrInvalid):
		return status.Error(codes.InvalidArgument, "图形验证失败，请重试")
	case errors.Is(err, captcha.ErrLimited):
		return status.Error(codes.ResourceExhausted, "请稍后再试")
	default:
		return status.Error(codes.Unavailable, "图形验证暂不可用")
	}
}

// verifyCaptcha 在操作账号前消费一次挑战。即使点数或坐标非法也交由校验层统一限流、作废。
func verifyCaptcha(ctx context.Context, deps *svc.ServiceContext, purpose, source, id string, input []*pb.CaptchaPoint) error {
	var points []captcha.Point
	if len(input) == 3 {
		for _, p := range input {
			points = append(points, captcha.Point{X: p.GetX(), Y: p.GetY()})
		}
	}
	if err := captcha.Verify(ctx, deps.Cache, purpose, source, id, points); err != nil {
		return captchaError(err)
	}
	return nil
}
