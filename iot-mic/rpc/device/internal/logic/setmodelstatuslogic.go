package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
)

// SetModelStatusLogic 处理启停型号请求。
type SetModelStatusLogic struct {
	ctx   context.Context
	store model.Catalog
}

// NewSetModelStatusLogic 绑定本次请求与型号目录。
func NewSetModelStatusLogic(ctx context.Context, s *svc.ServiceContext) *SetModelStatusLogic {
	return &SetModelStatusLogic{ctx: ctx, store: s.Catalog}
}

// SetModelStatus 启停型号。
func (l *SetModelStatusLogic) SetModelStatus(in *pb.CatalogStatusRequest) (*pb.CatalogWriteResponse, error) {
	return setCatalogStatus(l.ctx, l.store, model.ModelKind, in)
}
