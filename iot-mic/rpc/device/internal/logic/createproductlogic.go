package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// CreateProductLogic 处理创建产品系列请求。
type CreateProductLogic struct {
	ctx   context.Context
	store model.Catalog
}

// NewCreateProductLogic 绑定本次请求与产品系列目录。
func NewCreateProductLogic(ctx context.Context, s *svc.ServiceContext) *CreateProductLogic {
	return &CreateProductLogic{ctx: ctx, store: s.Catalog}
}

// CreateProduct 创建产品系列。
func (l *CreateProductLogic) CreateProduct(in *pb.CatalogCreateRequest) (*pb.CatalogWriteResponse, error) {
	if in == nil {
		return nil, status.Error(codes.InvalidArgument, "缺少目录请求")
	}
	return createCatalog(l.ctx, l.store, model.ProductKind, in.Code, in.Name, in.Enabled, nil)
}
