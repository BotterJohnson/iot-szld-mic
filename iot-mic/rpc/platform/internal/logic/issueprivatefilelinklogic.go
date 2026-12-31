package logic

import (
	"context"
	"time"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// IssuePrivateFileLinkLogic 负责签发仅限当前用户的短期下载链接。
type IssuePrivateFileLinkLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewIssuePrivateFileLinkLogic 为本次文件请求绑定服务上下文。
func NewIssuePrivateFileLinkLogic(ctx context.Context, s *svc.ServiceContext) *IssuePrivateFileLinkLogic {
	return &IssuePrivateFileLinkLogic{ctx: ctx, svcCtx: s}
}

// IssuePrivateFileLink 签发仅限当前用户的短期下载链接。
func (l *IssuePrivateFileLinkLogic) IssuePrivateFileLink(in *pb.PrivateFileTarget) (*pb.PrivateFileLink, error) {
	if _, err := filesObject(l.ctx, l.svcCtx, in, true); err != nil {
		return nil, err
	}
	return filesIssue(in.ActorId, *in.Id, time.Now().Unix())
}
