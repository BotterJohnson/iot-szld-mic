package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// ListProductsLogic 处理分页查询产品系列请求。
type ListProductsLogic struct {
	ctx   context.Context
	store model.Catalog
}

// NewListProductsLogic 绑定本次请求与产品系列目录。
func NewListProductsLogic(ctx context.Context, s *svc.ServiceContext) *ListProductsLogic {
	return &ListProductsLogic{ctx: ctx, store: s.Catalog}
}

// ListProducts 分页查询产品系列。
func (l *ListProductsLogic) ListProducts(in *pb.CatalogListRequest) (*pb.CatalogListResponse, error) {
	return listCatalog(l.ctx, l.store, model.ProductKind, in)
}
