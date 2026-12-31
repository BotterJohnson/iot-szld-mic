package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// SetProductStatusLogic 处理启停产品系列请求。
type SetProductStatusLogic struct {
	ctx   context.Context
	store model.Catalog
}

// NewSetProductStatusLogic 绑定本次请求与产品系列目录。
func NewSetProductStatusLogic(ctx context.Context, s *svc.ServiceContext) *SetProductStatusLogic {
	return &SetProductStatusLogic{ctx: ctx, store: s.Catalog}
}

// SetProductStatus 启停产品系列。
func (l *SetProductStatusLogic) SetProductStatus(in *pb.CatalogStatusRequest) (*pb.CatalogWriteResponse, error) {
	return setCatalogStatus(l.ctx, l.store, model.ProductKind, in)
}
