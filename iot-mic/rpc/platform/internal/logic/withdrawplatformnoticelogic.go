package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// WithdrawPlatformNoticeLogic 处理撤回公告请求。
type WithdrawPlatformNoticeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewWithdrawPlatformNoticeLogic 绑定本次请求和服务依赖。
func NewWithdrawPlatformNoticeLogic(ctx context.Context, s *svc.ServiceContext) *WithdrawPlatformNoticeLogic {
	return &WithdrawPlatformNoticeLogic{ctx: ctx, svcCtx: s}
}

// WithdrawPlatformNotice 撤回公告。
func (l *WithdrawPlatformNoticeLogic) WithdrawPlatformNotice(in *pb.PlatformNoticeTarget) (*pb.PlatformNoticeSaved, error) {
	return noticeCall(l.ctx, l.svcCtx, in.GetActorId(), in, false, model.Notices.WithdrawPlatformNotice)
}
