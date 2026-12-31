package logic

import (
	"context"
	"strings"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ListUsersLogic 按目标入口、启停状态和字面关键词筛选账号。
type ListUsersLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewListUsersLogic 绑定本次请求和身份服务依赖。
func NewListUsersLogic(ctx context.Context, s *svc.ServiceContext) *ListUsersLogic {
	return &ListUsersLogic{ctx: ctx, svcCtx: s, Logger: logx.WithContext(ctx)}
}

// ListUsers 按目标入口、启停状态和字面关键词筛选账号。
func (l *ListUsersLogic) ListUsers(in *pb.UserAdminListRequest) (*pb.UserAdminListReply, error) {
	if in == nil || in.Client != "web" && in.Client != "mini" || in.Page < 1 || in.PageSize < 1 || in.PageSize > 100 ||
		strings.ContainsRune(in.Keyword, 0) {
		return nil, status.Error(codes.InvalidArgument, "列表条件无效")
	}
	if err := adminRead(l.ctx, l.svcCtx, in.ActorId, "user.read", in.Client); err != nil {
		return nil, err
	}
	const filter = ` FROM identity.sys_user WHERE client=$1 AND ($2::boolean IS NULL OR enabled=$2)
 AND ($3::text='' OR strpos(lower(username),lower($3))>0 OR strpos(lower(display_name),lower($3))>0 OR strpos(mobile,$3)>0)`
	reply := &pb.UserAdminListReply{}
	if err := l.svcCtx.DB.QueryRowContext(l.ctx, "SELECT count(*)"+filter, in.Client, in.Enabled, in.Keyword).Scan(&reply.Total); err != nil {
		return nil, adminError(err)
	}
	rows, err := l.svcCtx.DB.QueryContext(l.ctx, `SELECT id,client,COALESCE(username,''),display_name,COALESCE(mobile,''),enabled,mobile_verified_at IS NOT NULL`+
		filter+" ORDER BY id DESC LIMIT $4 OFFSET $5", in.Client, in.Enabled, in.Keyword, in.PageSize, int64(in.Page-1)*int64(in.PageSize))
	if err != nil {
		return nil, adminError(err)
	}
	defer rows.Close()
	for rows.Next() {
		u := &pb.UserAdminItem{}
		if err := rows.Scan(&u.Id, &u.Client, &u.Username, &u.DisplayName, &u.Mobile, &u.Enabled, &u.MobileVerified); err != nil {
			return nil, adminError(err)
		}
		reply.Items = append(reply.Items, u)
	}
	if err := rows.Err(); err != nil {
		return nil, adminError(err)
	}
	return reply, nil
}
