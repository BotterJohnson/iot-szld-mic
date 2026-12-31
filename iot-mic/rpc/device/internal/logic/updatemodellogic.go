package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// UpdateModelLogic 处理编辑型号请求。
type UpdateModelLogic struct {
	ctx   context.Context
	store model.Catalog
}

// NewUpdateModelLogic 绑定本次请求与型号目录。
func NewUpdateModelLogic(ctx context.Context, s *svc.ServiceContext) *UpdateModelLogic {
	return &UpdateModelLogic{ctx: ctx, store: s.Catalog}
}

// UpdateModel 编辑型号。
func (l *UpdateModelLogic) UpdateModel(in *pb.CatalogModelUpdateRequest) (*pb.CatalogWriteResponse, error) {
	if in == nil {
		return nil, status.Error(codes.InvalidArgument, "缺少目录请求")
	}
	return updateCatalog(l.ctx, l.store, model.ModelKind, in.Id, in.Name, in.ProductId)
}
