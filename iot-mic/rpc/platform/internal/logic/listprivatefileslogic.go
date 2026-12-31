package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// ListPrivateFilesLogic 负责分页查询私有文件。
type ListPrivateFilesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewListPrivateFilesLogic 为本次文件请求绑定服务上下文。
func NewListPrivateFilesLogic(ctx context.Context, s *svc.ServiceContext) *ListPrivateFilesLogic {
	return &ListPrivateFilesLogic{ctx: ctx, svcCtx: s}
}

// ListPrivateFiles 分页查询私有文件。
func (l *ListPrivateFilesLogic) ListPrivateFiles(in *pb.PrivateFileFilter) (*pb.PrivateFileList, error) {
	if in.GetActorId() <= 0 {
		return nil, filesDenied
	}
	if !filesPage(in.Page, in.PageSize, in.Keyword) {
		return nil, filesBad
	}
	switch in.Status {
	case "", "pending", "ready", "deleted":
	default:
		return nil, filesBad
	}
	if l.svcCtx == nil || l.svcCtx.Files == nil {
		return nil, fileUnavailable
	}
	// 先限定本次授权范围，再筛选分类与状态。
	return filesTx(l.ctx, l.svcCtx, true, func(store model.Files) (*pb.PrivateFileList, error) { return store.List(l.ctx, in) })
}
