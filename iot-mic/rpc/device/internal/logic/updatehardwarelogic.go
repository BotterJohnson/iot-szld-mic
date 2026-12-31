package logic

import (
	"context"

	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/model"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/internal/svc"
	"github.com/BotterJohnson/iot-szld-mic/rpc/device/pb/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// UpdateHardwareLogic 处理编辑硬件码请求。
type UpdateHardwareLogic struct {
	ctx   context.Context
	store model.Catalog
}

// NewUpdateHardwareLogic 绑定本次请求与硬件码目录。
func NewUpdateHardwareLogic(ctx context.Context, s *svc.ServiceContext) *UpdateHardwareLogic {
	return &UpdateHardwareLogic{ctx: ctx, store: s.Catalog}
}

// UpdateHardware 编辑硬件码。
func (l *UpdateHardwareLogic) UpdateHardware(in *pb.CatalogUpdateRequest) (*pb.CatalogWriteResponse, error) {
	if in == nil {
		return nil, status.Error(codes.InvalidArgument, "缺少目录请求")
	}
	return updateCatalog(l.ctx, l.store, model.HardwareKind, in.Id, in.Name, nil)
}
