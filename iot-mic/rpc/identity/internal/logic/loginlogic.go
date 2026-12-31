package logic

import (
	"context"
	"database/sql"
	"errors"
	"net/netip"
	"strings"
	"unicode/utf8"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// LoginLogic 验证密码与当次有效授权，失败详情只交给内部审计。
type LoginLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewLoginLogic 绑定本次请求上下文和身份服务依赖。
func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// Login 验证密码与当次有效授权，失败详情只交给内部审计。
func (l *LoginLogic) Login(in *pb.LoginRequest) (*pb.LoginReply, error) {
	source, err := netip.ParseAddr(in.GetSource())
	if err != nil || in.Username == "" || strings.TrimSpace(in.Username) != in.Username ||
		utf8.RuneCountInString(in.Username) > 64 || strings.ContainsRune(in.Username, 0) ||
		len(in.Password) == 0 || len(in.Password) > 256 {
		return nil, status.Error(codes.InvalidArgument, "登录参数错误")
	}

	ip := source.Unmap().String()
	if err := verifyCaptcha(l.ctx, l.svcCtx, "login", ip, in.ChallengeId, in.Points); err != nil {
		return nil, err
	}
	account := strings.ToLower(in.Username)
	sessions := l.svcCtx.Sessions
	if err := sessions.CheckLogin(l.ctx, account, ip); err != nil {
		return nil, authError(err)
	}
	verifier := l.svcCtx.Verifier
	if verifier == nil {
		verifier = localPasswordVerifier{users: l.svcCtx.Users}
	}
	proof, err := verifier.Verify(l.ctx, in.Username, in.Password)
	if err != nil {
		return nil, authError(err)
	}
	reply := &pb.LoginReply{Result: "failure", UserId: proof.LocalUserID}
	if proof.WithCurrent == nil || proof.LocalUserID == nil {
		if err := sessions.FailLogin(l.ctx, account, ip); err != nil {
			return nil, authError(err)
		}
		return reply, nil
	}
	id := *proof.LocalUserID
	if id <= 0 {
		reply.Result = "denied"
		return reply, nil
	}
	p, err := authorizedProfile(l.ctx, l.svcCtx, id)
	if status.Code(err) == codes.Unauthenticated || status.Code(err) == codes.PermissionDenied {
		reply.Result = "denied"
		return reply, nil
	}
	if err != nil {
		return nil, err
	}
	// 本地授权通过后再复核当次身份，避免凭据变更后签发旧会话。
	err = proof.WithCurrent(func() error {
		if err := sessions.ClearFailures(l.ctx, account); err != nil {
			return err
		}
		tokens, err := sessions.Create(l.ctx, id)
		if err != nil {
			return err
		}
		reply.Session = sessionReply(p, tokens)
		return nil
	})
	if errors.Is(err, sql.ErrNoRows) || (err == nil && reply.Session == nil) {
		reply.Result = "denied"
		return reply, nil
	}
	if err != nil {
		return nil, authError(err)
	}
	reply.Result = "success"
	return reply, nil
}
