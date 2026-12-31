package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// ListPlatformNoticesLogic 处理查询公告管理列表请求。
type ListPlatformNoticesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewListPlatformNoticesLogic 绑定本次请求和服务依赖。
func NewListPlatformNoticesLogic(ctx context.Context, s *svc.ServiceContext) *ListPlatformNoticesLogic {
	return &ListPlatformNoticesLogic{ctx: ctx, svcCtx: s}
}

// ListPlatformNotices 查询公告管理列表。
func (l *ListPlatformNoticesLogic) ListPlatformNotices(in *pb.PlatformNoticeQuery) (*pb.PlatformNoticeList, error) {
	return noticeCall(l.ctx, l.svcCtx, in.GetActorId(), in, true, model.Notices.ListPlatformNotices)
}
