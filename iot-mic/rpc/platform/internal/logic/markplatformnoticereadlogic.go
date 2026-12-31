package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// MarkPlatformNoticeReadLogic 处理登记本人首次阅读请求。
type MarkPlatformNoticeReadLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewMarkPlatformNoticeReadLogic 绑定本次请求和服务依赖。
func NewMarkPlatformNoticeReadLogic(ctx context.Context, s *svc.ServiceContext) *MarkPlatformNoticeReadLogic {
	return &MarkPlatformNoticeReadLogic{ctx: ctx, svcCtx: s}
}

// MarkPlatformNoticeRead 登记本人首次阅读。
func (l *MarkPlatformNoticeReadLogic) MarkPlatformNoticeRead(in *pb.PlatformInboxTarget) (*pb.PlatformFirstRead, error) {
	return noticeCall(l.ctx, l.svcCtx, in.GetActorId(), in, false, model.Notices.MarkPlatformNoticeRead)
}
