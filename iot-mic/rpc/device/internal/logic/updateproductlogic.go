package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// UpdateProductLogic 处理编辑产品系列请求。
type UpdateProductLogic struct {
	ctx   context.Context
	store model.Catalog
}

// NewUpdateProductLogic 绑定本次请求与产品系列目录。
func NewUpdateProductLogic(ctx context.Context, s *svc.ServiceContext) *UpdateProductLogic {
	return &UpdateProductLogic{ctx: ctx, store: s.Catalog}
}

// UpdateProduct 编辑产品系列。
func (l *UpdateProductLogic) UpdateProduct(in *pb.CatalogUpdateRequest) (*pb.CatalogWriteResponse, error) {
	if in == nil {
		return nil, status.Error(codes.InvalidArgument, "缺少目录请求")
	}
	return updateCatalog(l.ctx, l.store, model.ProductKind, in.Id, in.Name, nil)
}
