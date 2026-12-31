package logic

import (
	"context"
	"database/sql"
	"errors"

	"github.com/BotterJohnson/iot-szld-mic/internal/avatarkey"
	"github.com/BotterJohnson/iot-szld-mic/internal/errtrace"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ResolveAvatarLogic 只解析由身份服务生成且当前仍绑定的公开头像地址。
type ResolveAvatarLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewResolveAvatarLogic 绑定本次请求上下文和身份存储。
func NewResolveAvatarLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ResolveAvatarLogic {
	return &ResolveAvatarLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ResolveAvatar 核验随机令牌并按当前绑定解析头像。
func (l *ResolveAvatarLogic) ResolveAvatar(in *pb.ResolveAvatarRequest) (*pb.ResolveAvatarReply, error) {
	var q adminQuery
	if l.svcCtx != nil && l.svcCtx.DB != nil {
		q = l.svcCtx.DB
	}
	return resolveAvatar(l.ctx, q, in.GetToken())
}

// resolveAvatar 只按规范完整地址精确查当前绑定，查不到或归属不符统一返回未找到。
func resolveAvatar(ctx context.Context, q adminQuery, token string) (*pb.ResolveAvatarReply, error) {
	if !avatarkey.ValidToken(token) {
		return nil, avatarFailure(ctx, errtrace.IdentityAvatarTokenInvalid)
	}
	address, err := avatarkey.PublicURL(token)
	if err != nil {
		return nil, avatarFailure(ctx, errtrace.IdentityAvatarOriginInvalid)
	}
	if q == nil {
		return nil, avatarFailure(ctx, errtrace.IdentityAvatarDBUnavailable)
	}
	var ref pb.ResolveAvatarReply
	err = q.QueryRowContext(ctx, `SELECT user_id,client,coalesce(avatar_key,'')
		FROM identity.sys_user_profile WHERE avatar_url=$1`, address).Scan(&ref.TargetId, &ref.Client, &ref.ObjectKey)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, avatarFailure(ctx, errtrace.IdentityAvatarNotBound)
	}
	if err != nil {
		errtrace.RecordFailure(ctx, errtrace.IdentityAvatarDBUnavailable, errtrace.Detail{})
		return nil, adminError(err)
	}
	if !avatarkey.Valid(ref.Client, ref.TargetId, ref.ObjectKey) {
		return nil, avatarFailure(ctx, errtrace.IdentityAvatarBindingInvalid)
	}
	return &ref, nil
}

// avatarFailure 通过固定原因区分配置、查询和归属错误，拒绝回显原始地址或令牌。
func avatarFailure(ctx context.Context, reason errtrace.Reason) error {
	errtrace.RecordFailure(ctx, reason, errtrace.Detail{})
	if reason == errtrace.IdentityAvatarOriginInvalid || reason == errtrace.IdentityAvatarDBUnavailable {
		return status.Error(codes.Unavailable, "头像服务暂不可用")
	}
	return status.Error(codes.NotFound, "头像不存在")
}
