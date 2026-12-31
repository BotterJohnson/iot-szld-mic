package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// CreatePlatformNoticeLogic 处理创建公告草稿请求。
type CreatePlatformNoticeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewCreatePlatformNoticeLogic 绑定本次请求和服务依赖。
func NewCreatePlatformNoticeLogic(ctx context.Context, s *svc.ServiceContext) *CreatePlatformNoticeLogic {
	return &CreatePlatformNoticeLogic{ctx: ctx, svcCtx: s}
}

// CreatePlatformNotice 创建公告草稿。
func (l *CreatePlatformNoticeLogic) CreatePlatformNotice(in *pb.PlatformNoticeCreate) (*pb.PlatformNoticeSaved, error) {
	return noticeCall(l.ctx, l.svcCtx, in.GetActorId(), in, false, model.Notices.CreatePlatformNotice)
}
