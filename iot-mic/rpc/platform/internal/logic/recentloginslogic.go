package logic

import (
	"context"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

// RecentLoginsLogic 查询当前用户最近登录记录。
type RecentLoginsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewRecentLoginsLogic 绑定当前审计请求的上下文及数据库连接。
func NewRecentLoginsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RecentLoginsLogic {
	return &RecentLoginsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// RecentLogins 仅按已校验的 Web 用户取最近五条，未授权的来源不从数据库读出。
func (l *RecentLoginsLogic) RecentLogins(in *pb.RecentLoginsRequest) (*pb.RecentLoginsReply, error) {
	if in == nil {
		return nil, status.Error(codes.InvalidArgument, "缺少查询条件")
	}
	if l.svcCtx.DB == nil {
		return nil, auditUnavailable
	}
	rows, err := l.svcCtx.DB.QueryContext(l.ctx, `SELECT occurred_at, result,
    CASE WHEN $2 THEN coalesce(source_network::text, '') ELSE '' END
    FROM platform.sys_login_log WHERE client='web' AND user_id=$1
    ORDER BY occurred_at DESC,id DESC LIMIT 5`, in.UserId, in.IncludeSource)
	if err != nil {
		return nil, auditUnavailable
	}
	defer rows.Close()
	reply := &pb.RecentLoginsReply{}
	for rows.Next() {
		var at time.Time
		item := &pb.LoginRecord{}
		if err := rows.Scan(&at, &item.Result, &item.SourceNetwork); err != nil {
			return nil, auditUnavailable
		}
		item.OccurredAt = at.Unix()
		item.SourceNetwork = maskedNetwork(item.SourceNetwork)
		reply.Items = append(reply.Items, item)
	}
	if rows.Err() != nil {
		return nil, auditUnavailable
	}
	return reply, nil
}
