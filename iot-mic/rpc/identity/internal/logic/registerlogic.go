package logic

import (
	"context"
	"net/netip"
	"strings"
	"unicode/utf8"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/password"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// RegisterLogic 处理 Web 账号自助注册。
type RegisterLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewRegisterLogic 绑定本次请求与身份服务依赖。
func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// Register 只创建禁用且无角色的新账号，用户名已占用时不覆盖。
func (l *RegisterLogic) Register(in *pb.RegisterRequest) (*pb.RegisterReply, error) {
	source, err := netip.ParseAddr(in.GetSource())
	if err != nil || in.Username == "" || strings.TrimSpace(in.Username) != in.Username ||
		utf8.RuneCountInString(in.Username) > 64 || strings.ContainsAny(in.Username, "\x00\r\n") ||
		len(in.Password) < 12 || len(in.Password) > 256 || strings.TrimSpace(in.Password) == "" {
		return nil, status.Error(codes.InvalidArgument, "注册参数错误")
	}
	ip := source.Unmap().String()
	if err := verifyCaptcha(l.ctx, l.svcCtx, "register", ip, in.ChallengeId, in.Points); err != nil {
		return nil, err
	}
	if err := l.svcCtx.Sessions.CheckRegistration(l.ctx, strings.ToLower(in.Username), ip); err != nil {
		return nil, authError(err)
	}
	hash, err := password.Hash(in.Password)
	if err != nil {
		return nil, authError(err)
	}
	created, err := l.svcCtx.Users.CreatePending(l.ctx, in.Username, hash)
	if err != nil {
		return nil, authError(err)
	}
	if !created {
		return nil, status.Error(codes.AlreadyExists, "登录名不可用")
	}
	return &pb.RegisterReply{PendingApproval: true}, nil
}
