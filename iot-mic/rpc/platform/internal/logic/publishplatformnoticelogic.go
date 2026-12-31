package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// PublishPlatformNoticeLogic 处理发布公告请求。
type PublishPlatformNoticeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewPublishPlatformNoticeLogic 绑定本次请求和服务依赖。
func NewPublishPlatformNoticeLogic(ctx context.Context, s *svc.ServiceContext) *PublishPlatformNoticeLogic {
	return &PublishPlatformNoticeLogic{ctx: ctx, svcCtx: s}
}

// PublishPlatformNotice 发布公告。
func (l *PublishPlatformNoticeLogic) PublishPlatformNotice(in *pb.PlatformNoticePublish) (*pb.PlatformNoticeSaved, error) {
	return noticeCall(l.ctx, l.svcCtx, in.GetActorId(), in, false, model.Notices.PublishPlatformNotice)
}
