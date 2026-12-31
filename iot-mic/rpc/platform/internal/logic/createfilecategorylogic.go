package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/platform/pb/pb"
)

// CreateFileCategoryLogic 负责创建私有文件分类。
type CreateFileCategoryLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewCreateFileCategoryLogic 为本次文件请求绑定服务上下文。
func NewCreateFileCategoryLogic(ctx context.Context, s *svc.ServiceContext) *CreateFileCategoryLogic {
	return &CreateFileCategoryLogic{ctx: ctx, svcCtx: s}
}

// CreateFileCategory 创建私有文件分类。
func (l *CreateFileCategoryLogic) CreateFileCategory(in *pb.NewFileCategory) (*pb.FileCategorySaved, error) {
	if in.GetActorId() <= 0 {
		return nil, filesDenied
	}
	if !filesCode.MatchString(in.Code) || !filesCategory(in.Name, in.Description, in.Enabled, in.SortOrder) {
		return nil, filesBad
	}
	// 由数据库唯一键处理并发创建。
	return filesTx(l.ctx, l.svcCtx, false, func(store model.Files) (*pb.FileCategorySaved, error) { return store.CreateCategory(l.ctx, in) })
}
