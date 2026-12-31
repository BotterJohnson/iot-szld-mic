package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// SetHardwareStatusLogic 处理启停硬件码请求。
type SetHardwareStatusLogic struct {
	ctx   context.Context
	store model.Catalog
}

// NewSetHardwareStatusLogic 绑定本次请求与硬件码目录。
func NewSetHardwareStatusLogic(ctx context.Context, s *svc.ServiceContext) *SetHardwareStatusLogic {
	return &SetHardwareStatusLogic{ctx: ctx, store: s.Catalog}
}

// SetHardwareStatus 启停硬件码。
func (l *SetHardwareStatusLogic) SetHardwareStatus(in *pb.CatalogStatusRequest) (*pb.CatalogWriteResponse, error) {
	return setCatalogStatus(l.ctx, l.store, model.HardwareKind, in)
}
