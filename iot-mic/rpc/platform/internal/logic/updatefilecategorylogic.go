package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// UpdateFileCategoryLogic 负责修改或启停私有文件分类。
type UpdateFileCategoryLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewUpdateFileCategoryLogic 为本次文件请求绑定服务上下文。
func NewUpdateFileCategoryLogic(ctx context.Context, s *svc.ServiceContext) *UpdateFileCategoryLogic {
	return &UpdateFileCategoryLogic{ctx: ctx, svcCtx: s}
}

// UpdateFileCategory 修改或启停私有文件分类。
func (l *UpdateFileCategoryLogic) UpdateFileCategory(in *pb.EditFileCategory) (*pb.FileCategorySaved, error) {
	if in.GetActorId() <= 0 {
		return nil, filesDenied
	}
	if in.Id == nil || !filesCategory(in.Name, in.Description, in.Enabled, in.SortOrder) {
		return nil, filesBad
	}
	// 仅在分类行锁中计算实际变更。
	return filesTx(l.ctx, l.svcCtx, false, func(store model.Files) (*pb.FileCategorySaved, error) { return store.EditCategory(l.ctx, in) })
}
