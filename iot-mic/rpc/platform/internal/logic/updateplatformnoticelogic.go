package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// UpdatePlatformNoticeLogic 处理修改公告草稿请求。
type UpdatePlatformNoticeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewUpdatePlatformNoticeLogic 绑定本次请求和服务依赖。
func NewUpdatePlatformNoticeLogic(ctx context.Context, s *svc.ServiceContext) *UpdatePlatformNoticeLogic {
	return &UpdatePlatformNoticeLogic{ctx: ctx, svcCtx: s}
}

// UpdatePlatformNotice 修改公告草稿。
func (l *UpdatePlatformNoticeLogic) UpdatePlatformNotice(in *pb.PlatformNoticeEdit) (*pb.PlatformNoticeSaved, error) {
	return noticeCall(l.ctx, l.svcCtx, in.GetActorId(), in, false, model.Notices.UpdatePlatformNotice)
}
