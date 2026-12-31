package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/identity/pb/pb"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ApproveUserLogic 审批已获得角色的禁用 Web 账号。
type ApproveUserLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

// NewApproveUserLogic 绑定本次请求和身份服务依赖。
func NewApproveUserLogic(ctx context.Context, s *svc.ServiceContext) *ApproveUserLogic {
	return &ApproveUserLogic{ctx: ctx, svcCtx: s, Logger: logx.WithContext(ctx)}
}

// ApproveUser 审批已获得角色的禁用 Web 账号。
func (l *ApproveUserLogic) ApproveUser(in *pb.UserAdminApproveRequest) (*pb.UserAdminWriteReply, error) {
	if in == nil || in.Client != "web" {
		return nil, status.Error(codes.InvalidArgument, "仅可审批管理端账号")
	}
	return changeUserStatus(l.ctx, l.svcCtx, in.ActorId, in.Client, in.Id, true, true)
}
