package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// ListFileCategoriesLogic 负责分页查看私有文件分类。
type ListFileCategoriesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewListFileCategoriesLogic 为本次文件请求绑定服务上下文。
func NewListFileCategoriesLogic(ctx context.Context, s *svc.ServiceContext) *ListFileCategoriesLogic {
	return &ListFileCategoriesLogic{ctx: ctx, svcCtx: s}
}

// ListFileCategories 分页查看私有文件分类。
func (l *ListFileCategoriesLogic) ListFileCategories(in *pb.FileCategoryFilter) (*pb.FileCategoryList, error) {
	if in.GetActorId() <= 0 {
		return nil, filesDenied
	}
	if !filesPage(in.Page, in.PageSize, in.Keyword) {
		return nil, filesBad
	}
	// 分页和总数共享事务快照。
	return filesTx(l.ctx, l.svcCtx, true, func(store model.Files) (*pb.FileCategoryList, error) { return store.Categories(l.ctx, in) })
}
