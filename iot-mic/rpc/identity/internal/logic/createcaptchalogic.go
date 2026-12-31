package logic

import (
	"context"
	"net/netip"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/captcha"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// CreateCaptchaLogic 提供登录和注册的图形挑战。
type CreateCaptchaLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewCreateCaptchaLogic 绑定请求上下文与 Redis 连接池。
func NewCreateCaptchaLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateCaptchaLogic {
	return &CreateCaptchaLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// CreateCaptcha 生成两分钟内有效的图形，由登录或注册一次性校验。
func (l *CreateCaptchaLogic) CreateCaptcha(in *pb.CreateCaptchaRequest) (*pb.CreateCaptchaReply, error) {
	source, err := netip.ParseAddr(in.GetSource())
	if err != nil || (in.Purpose != "login" && in.Purpose != "register") {
		return nil, status.Error(codes.InvalidArgument, "图形参数错误")
	}
	ch, err := captcha.Create(l.ctx, l.svcCtx.Cache, in.Purpose, source.Unmap().String(), in.PreviousId)
	if err != nil {
		return nil, captchaError(err)
	}
	return &pb.CreateCaptchaReply{ChallengeId: ch.ID, Image: ch.Image, ExpiresAt: ch.ExpiresAt}, nil
}
