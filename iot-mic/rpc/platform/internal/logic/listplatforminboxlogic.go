package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// ListPlatformInboxLogic 处理读取本人消息请求。
type ListPlatformInboxLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewListPlatformInboxLogic 绑定本次请求和服务依赖。
func NewListPlatformInboxLogic(ctx context.Context, s *svc.ServiceContext) *ListPlatformInboxLogic {
	return &ListPlatformInboxLogic{ctx: ctx, svcCtx: s}
}

// ListPlatformInbox 读取本人消息。
func (l *ListPlatformInboxLogic) ListPlatformInbox(in *pb.PlatformInboxQuery) (*pb.PlatformInboxList, error) {
	return noticeCall(l.ctx, l.svcCtx, in.GetActorId(), in, true, model.Notices.ListPlatformInbox)
}
