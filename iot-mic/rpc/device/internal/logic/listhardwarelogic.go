package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// ListHardwareLogic 处理分页查询硬件码请求。
type ListHardwareLogic struct {
	ctx   context.Context
	store model.Catalog
}

// NewListHardwareLogic 绑定本次请求与硬件码目录。
func NewListHardwareLogic(ctx context.Context, s *svc.ServiceContext) *ListHardwareLogic {
	return &ListHardwareLogic{ctx: ctx, store: s.Catalog}
}

// ListHardware 分页查询硬件码。
func (l *ListHardwareLogic) ListHardware(in *pb.CatalogListRequest) (*pb.CatalogListResponse, error) {
	return listCatalog(l.ctx, l.store, model.HardwareKind, in)
}
