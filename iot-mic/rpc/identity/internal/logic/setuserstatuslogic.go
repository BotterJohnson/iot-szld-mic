package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// SetUserStatusLogic 启停账号，停用后使旧会话失效。
type SetUserStatusLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewSetUserStatusLogic 绑定本次请求和身份服务依赖。
func NewSetUserStatusLogic(ctx context.Context, s *svc.ServiceContext) *SetUserStatusLogic {
	return &SetUserStatusLogic{ctx: ctx, svcCtx: s, Logger: logx.WithContext(ctx)}
}

// SetUserStatus 启停账号，停用后使旧会话失效。
func (l *SetUserStatusLogic) SetUserStatus(in *pb.UserAdminStatusRequest) (*pb.UserAdminWriteReply, error) {
	if in == nil || in.Enabled == nil || in.Client != "web" && in.Client != "mini" {
		return nil, status.Error(codes.InvalidArgument, "启停参数无效")
	}
	return changeUserStatus(l.ctx, l.svcCtx, in.ActorId, in.Client, in.Id, *in.Enabled, false)
}
